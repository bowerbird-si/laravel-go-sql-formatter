// Ported from doctrine/sql-formatter 1.5.4 (MIT License).
// https://github.com/doctrine/sql-formatter

package sqlformatter

import "strings"

// Tokenizer breaks a SQL string into a linear stream of lexical [Token] values
// wrapped in a [Cursor]. It corresponds to PHP's Doctrine\SqlFormatter\Tokenizer.
//
// Tokenization runs in linear O(n) time without backtracking regular
// expressions, while reproducing doctrine/sql-formatter 1.5.4 token boundaries
// and types byte-for-byte.
type Tokenizer struct{}

// NewTokenizer returns a concurrency-safe [Tokenizer].
func NewTokenizer() *Tokenizer {
	return &Tokenizer{}
}

// Tokenize breaks sql into tokens using a default [Tokenizer] and returns a
// [Cursor] positioned before the first token.
func Tokenize(sql string) *Cursor {
	return (&Tokenizer{}).Tokenize(sql)
}

// Tokenize breaks sql into lexical tokens and returns a [Cursor] positioned
// before the first token (PHP's Tokenizer::tokenize()).
func (*Tokenizer) Tokenize(sql string) *Cursor {
	if len(sql) == 0 {
		return NewCursor(nil)
	}

	upper := asciiUpper(sql)
	tokens := make([]Token, 0, max(len(sql)/4, 8))
	n := len(sql)

	for pos := 0; pos < n; {
		tokenType, end := nextToken(upper, pos)
		tokens = append(tokens, Token{
			tokenType: tokenType,
			value:     sql[pos:end],
		})
		pos = end
	}

	return &Cursor{
		tokens:   tokens,
		position: -1,
	}
}

func nextToken(upper string, pos int) (TokenType, int) {
	n := len(upper)
	c := upper[pos]

	// 1. Whitespace: \s+
	if isASCIISpace(c) {
		end := pos + 1
		for end < n && isASCIISpace(upper[end]) {
			end++
		}
		return TokenWhitespace, end
	}

	// 2. Single-line comment: (?:--|#(?!>))[^\n]*+
	if (c == '-' && pos+1 < n && upper[pos+1] == '-') ||
		(c == '#' && (pos+1 >= n || upper[pos+1] != '>')) {
		end := pos + 1
		if c == '-' {
			end = pos + 2
		}
		if idx := strings.IndexByte(upper[end:], '\n'); idx >= 0 {
			end += idx
		} else {
			end = n
		}
		return TokenComment, end
	}

	// 3. Block comment: /\*(?:[^*]+|\*(?!/))*+(?:\*|$)(?:/|$)
	if c == '/' && pos+1 < n && upper[pos+1] == '*' {
		if idx := strings.Index(upper[pos+2:], "*/"); idx >= 0 {
			return TokenBlockComment, pos + 2 + idx + 2
		}
		return TokenBlockComment, n
	}

	// 4. Backtick or square-bracket quoted identifier
	if end, ok := scanBacktickQuote(upper, pos); ok {
		return TokenBacktickQuote, end
	}

	// 5. Single or double quoted string
	if end, ok := scanQuote(upper, pos); ok {
		return TokenQuote, end
	}

	// 6. User-defined variable: [@:](?:[\w.$]++|backtick_quote|quote)
	if (c == '@' || c == ':') && pos+1 < n {
		next := upper[pos+1]
		if isVarWordByte(next) {
			end := pos + 2
			for end < n && isVarWordByte(upper[end]) {
				end++
			}
			return TokenVariable, end
		}
		if end, ok := scanBacktickQuote(upper, pos+1); ok {
			return TokenVariable, end
		}
		if end, ok := scanQuote(upper, pos+1); ok {
			return TokenVariable, end
		}
	}

	// 7. Number: (?:\d+(?:\.\d+)?|0x[\da-fA-F]+|0b[01]+)(?=$|\s|"'`|<boundaries>)
	// Note: because upstream runs strtoupper($string) before matching without /i,
	// 0x... and 0b... become 0X... and 0B... and never match as numbers in PHP 1.5.4.
	// Also note upstream's lookahead uses literal 3-byte "'` (no brackets).
	if c >= '0' && c <= '9' {
		if end, ok := scanNumber(upper, pos); ok {
			return TokenNumber, end
		}
	}

	// 8. Boundary punctuation
	if bLen := boundaryLen(upper, pos); bLen > 0 {
		return TokenBoundary, pos + bLen
	}

	// 9-11. Reserved keywords and functions (all start with ASCII A-Z in upper)
	if c >= 'A' && c <= 'Z' {
		notAfterDot := pos == 0 || upper[pos-1] != '.'

		// 9. Reserved toplevel: (?<!\.|\sCHARACTER\s(?=SET\s))<toplevel>(?=$|\s|<boundaries>)
		if notAfterDot {
			if end, ok := matchToplevel(upper, pos); ok {
				return TokenReservedToplevel, end
			}
		}

		// 10. Reserved newline: (?<!\.)<newline>(?=$|\s|<boundaries>)
		if notAfterDot {
			if end, ok := matchNewline(upper, pos); ok {
				return TokenReservedNewline, end
			}
		}

		// 11. Reserved keyword or function followed by optional whitespace and '('
		wordEnd := scanIdentEnd(upper, pos)
		word := upper[pos:wordEnd]
		if notAfterDot && atKeywordEnd(upper, wordEnd) {
			if _, ok := reservedKeywords[word]; ok {
				return TokenReserved, wordEnd
			}
		}
		if _, ok := functionKeywords[word]; ok {
			j := wordEnd
			for j < n && isASCIISpace(upper[j]) {
				j++
			}
			if j < n && upper[j] == '(' {
				return TokenReserved, wordEnd
			}
		}
	}

	// 12. Word: .*?(?=$|\s|["'`]|<boundaries>)
	end := pos + 1
	for end < n {
		b := upper[end]
		if isASCIISpace(b) || b == '"' || b == '\'' || b == '`' || boundaryLen(upper, end) > 0 {
			break
		}
		end++
	}
	return TokenWord, end
}

func scanBacktickQuote(s string, pos int) (int, bool) {
	n := len(s)
	switch s[pos] {
	case '`':
		for i := pos + 1; i < n; i++ {
			if s[i] == '`' {
				if i+1 < n && s[i+1] == '`' {
					i++
					continue
				}
				return closingEnd(s, i), true
			}
		}
		return n, true
	case '[':
		for i := pos + 1; i < n; i++ {
			if s[i] == ']' {
				if i+1 < n && s[i+1] == ']' {
					i++
					continue
				}
				return closingEnd(s, i), true
			}
		}
		return n, true
	default:
		return 0, false
	}
}

// closingEnd gives the end of a quoted token whose closing delimiter is at i.
// In the upstream patterns the loop alternative `(?:`|$)` (also `'`, `"` and
// `]`) takes a closing delimiter that is followed by `$`, and `$` matches
// before a final newline. The loop then reads that newline as ordinary
// content, so "a"\n is one quote token that includes the newline.
func closingEnd(s string, i int) int {
	if i+2 == len(s) && s[i+1] == '\n' {
		return len(s)
	}
	return i + 1
}

func scanQuote(s string, pos int) (int, bool) {
	q := s[pos]
	if q != '\'' && q != '"' {
		return 0, false
	}
	n := len(s)
	for i := pos + 1; i < n; i++ {
		b := s[i]
		if b == '\\' {
			i++
			continue
		}
		if b == q {
			if i+1 < n && s[i+1] == q {
				i++
				continue
			}
			return closingEnd(s, i), true
		}
	}
	return n, true
}

func scanNumber(s string, pos int) (int, bool) {
	n := len(s)
	intEnd := pos + 1
	for intEnd < n && s[intEnd] >= '0' && s[intEnd] <= '9' {
		intEnd++
	}

	// Try decimal part first (greedy \d+(?:\.\d+)?).
	if intEnd+1 < n && s[intEnd] == '.' && s[intEnd+1] >= '0' && s[intEnd+1] <= '9' {
		decEnd := intEnd + 2
		for decEnd < n && s[decEnd] >= '0' && s[decEnd] <= '9' {
			decEnd++
		}
		if atNumberEnd(s, decEnd) {
			return decEnd, true
		}
	}

	// Fall back to integer part (matches PCRE backtracking out of optional \.\d+).
	if atNumberEnd(s, intEnd) {
		return intEnd, true
	}
	return 0, false
}

func atNumberEnd(s string, idx int) bool {
	if idx >= len(s) {
		return true
	}
	if isASCIISpace(s[idx]) || boundaryLen(s, idx) > 0 {
		return true
	}
	// Upstream regex has literal `"'`` (without character class brackets) in NUMBER lookahead.
	return idx+3 <= len(s) && s[idx] == '"' && s[idx+1] == '\'' && s[idx+2] == '`'
}

func atKeywordEnd(s string, idx int) bool {
	if idx >= len(s) {
		return true
	}
	return isASCIISpace(s[idx]) || boundaryLen(s, idx) > 0
}

func boundaryLen(s string, pos int) int {
	switch s[pos] {
	case ':':
		if pos+1 < len(s) && s[pos+1] == ':' {
			return 2
		}
		return 1
	case '~':
		if pos+1 < len(s) && s[pos+1] == '*' {
			return 2
		}
		return 0
	case ',', ';', ')', '(', '.', '=', '<', '>', '+', '-', '*', '/', '!', '^', '%', '|', '&', '#':
		return 1
	default:
		return 0
	}
}

func matchToplevel(upper string, pos int) (int, bool) {
	// Upstream builds `UNION(?>\s+ALL|)` for the two-word keywords, with an
	// atomic group. When the second word is there but fails its lookahead
	// (`UNION ALLx`), the match does not fall back to the head alone, which
	// then matches as a plain reserved word. Without the second word
	// (`UNION SELECT`) the group matches nothing and the head is a top-level
	// word of its own.
	for _, phrase := range reservedToplevelMulti {
		if second, ok := secondWord(upper, pos, phrase[0], phrase[1]); ok {
			end := second + len(phrase[1])
			if atKeywordEnd(upper, end) {
				return end, true
			}
			return 0, false
		}
	}
	wordEnd := scanIdentEnd(upper, pos)
	if !atKeywordEnd(upper, wordEnd) {
		return 0, false
	}
	word := upper[pos:wordEnd]
	if _, ok := reservedToplevelSingle[word]; !ok {
		return 0, false
	}
	// Upstream negative lookbehind: (?<!\sCHARACTER\s(?=SET\s))
	if word == "SET" && wordEnd < len(upper) && isASCIISpace(upper[wordEnd]) &&
		pos >= 11 && isASCIISpace(upper[pos-1]) &&
		upper[pos-10:pos-1] == "CHARACTER" && isASCIISpace(upper[pos-11]) {
		return 0, false
	}
	return wordEnd, true
}

func matchNewline(upper string, pos int) (int, bool) {
	for _, phrase := range reservedNewlineMulti {
		if end, ok := matchMultiWord(upper, pos, phrase); ok {
			return end, true
		}
	}
	wordEnd := scanIdentEnd(upper, pos)
	if !atKeywordEnd(upper, wordEnd) {
		return 0, false
	}
	if _, ok := reservedNewlineSingle[upper[pos:wordEnd]]; ok {
		return wordEnd, true
	}
	return 0, false
}

// secondWord reports whether upper at pos is head, then `\s+`, then the
// start of second, and returns the offset of second.
func secondWord(upper string, pos int, head, second string) (int, bool) {
	cur := pos + len(head)
	if cur > len(upper) || upper[pos:cur] != head {
		return 0, false
	}
	wsStart := cur
	for cur < len(upper) && isASCIISpace(upper[cur]) {
		cur++
	}
	if cur == wsStart || !strings.HasPrefix(upper[cur:], second) {
		return 0, false
	}
	return cur, true
}

func matchMultiWord(upper string, pos int, words []string) (int, bool) {
	n := len(upper)
	cur := pos
	for i, w := range words {
		if i > 0 {
			wsStart := cur
			for cur < n && isASCIISpace(upper[cur]) {
				cur++
			}
			if cur == wsStart {
				return 0, false
			}
		}
		if cur+len(w) > n || upper[cur:cur+len(w)] != w {
			return 0, false
		}
		cur += len(w)
	}
	if !atKeywordEnd(upper, cur) {
		return 0, false
	}
	return cur, true
}

func scanIdentEnd(s string, pos int) int {
	n := len(s)
	end := pos
	for end < n && isWordByte(s[end]) {
		end++
	}
	return end
}

// isASCIISpace matches PHP 8 PCRE2 \s in byte mode: 0x09..0x0d and 0x20.
func isASCIISpace(b byte) bool {
	return b == ' ' || (b >= '\t' && b <= '\r')
}

func isWordByte(b byte) bool {
	return (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z') || (b >= '0' && b <= '9') || b == '_'
}

func isVarWordByte(b byte) bool {
	return isWordByte(b) || b == '.' || b == '$'
}

// asciiUpper converts ASCII a-z to A-Z while leaving all other bytes unchanged,
// matching PHP's strtoupper() in byte length and output.
func asciiUpper(s string) string {
	hasLower := false
	for i := 0; i < len(s); i++ {
		if s[i] >= 'a' && s[i] <= 'z' {
			hasLower = true
			break
		}
	}
	if !hasLower {
		return s
	}
	b := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'a' && c <= 'z' {
			c -= 'a' - 'A'
		}
		b[i] = c
	}
	return string(b)
}
