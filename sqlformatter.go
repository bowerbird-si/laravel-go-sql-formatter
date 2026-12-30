// Ported from doctrine/sql-formatter 1.5.4 (MIT License).
// https://github.com/doctrine/sql-formatter

package sqlformatter

import (
	"slices"
	"strings"
)

// Version is a fixed version string kept for compatibility.
//
// Deprecated: read the module version from [runtime/debug.ReadBuildInfo] instead.
const Version = "0.3.0"

// DefaultIndent is the default indentation string used by [Formatter.Format]
// (PHP's SqlFormatter::format() default $indentString = '  ').
const DefaultIndent = "  "

// MaxIndentDepth is the largest indentation depth that
// [Formatter.FormatWithIndent] emits.
//
// Every nesting level adds one indent string to each following line, so
// without a limit n nested opening parentheses would produce about n²/2
// bytes of indentation, as in PHP. Lines deeper than this many levels keep
// this many indent strings; the rest of the output does not change. PHP has
// no such limit.
const MaxIndentDepth = 128

type indentType uint8

const (
	indentTypeBlock indentType = iota + 1
	indentTypeSpecial
)

// Formatter pretty-prints, syntax-highlights, and compresses SQL queries. It
// corresponds to PHP's Doctrine\SqlFormatter\SqlFormatter.
//
// A Formatter is safe for concurrent use by multiple goroutines provided its
// configured [Highlighter] is safe for concurrent use (all built-in
// highlighters are immutable and concurrency-safe).
type Formatter struct {
	highlighter Highlighter
	tokenizer   *Tokenizer
}

// New constructs a [Formatter] using highlighter (PHP's
// SqlFormatter::__construct()). When highlighter is nil, it defaults to
// [NewHTMLHighlighter]().
func New(highlighter Highlighter) *Formatter {
	if highlighter == nil {
		highlighter = NewHTMLHighlighter()
	}
	return &Formatter{
		highlighter: highlighter,
		tokenizer:   NewTokenizer(),
	}
}

// Highlighter returns the [Highlighter] configured on f, or nil on a nil
// receiver.
func (f *Formatter) Highlighter() Highlighter {
	if f == nil {
		return nil
	}
	return f.highlighter
}

// Format formats and highlights sql using [DefaultIndent] ("  "), matching
// PHP's SqlFormatter::format($string).
func (f *Formatter) Format(sql string) string {
	return f.FormatWithIndent(sql, DefaultIndent)
}

// FormatWithIndent formats and highlights sql using indent for each
// indentation level, matching PHP's SqlFormatter::format($string, $indentString).
func (f *Formatter) FormatWithIndent(sql, indent string) string {
	h := f.effectiveHighlighter()
	tok := f.effectiveTokenizer()

	ret := make([]byte, 0, len(sql)*2)
	indentLevel := 0
	newline := false
	inlineParentheses := false
	increaseSpecialIndent := false
	increaseBlockIndent := false
	var indentTypes []indentType
	addedNewline := false
	inlineCount := 0
	inlineIndented := false
	clauseLimit := false

	appendTabs := func(level int) {
		for range min(max(level, 0), MaxIndentDepth) {
			ret = append(ret, '\t')
		}
	}

	appendNewLineIfNotAdded := func() {
		if addedNewline {
			return
		}
		ret = trimRightBytes(ret, ' ', '\t')
		ret = append(ret, '\n')
		appendTabs(indentLevel)
	}

	decreaseIndentationLevel := func() {
		if len(indentTypes) > 0 {
			indentTypes = indentTypes[:len(indentTypes)-1]
		}
		indentLevel--

		// PHP 8 throws ValueError when the level drops below zero right after
		// a newline (as for "a;)"), because it then repeats the tab a negative
		// number of times. This port keeps the text formatted so far and the
		// caller marks the unmatched token (see "Differences from PHP").
		if indentLevel < 0 {
			return
		}

		// The last line is indented one level deeper than the new level.
		lineTabs := min(indentLevel+1, MaxIndentDepth)
		tailLen := lineTabs + 1
		var lastPossiblyIndentLine []byte
		if tailLen >= len(ret) {
			lastPossiblyIndentLine = ret
		} else {
			lastPossiblyIndentLine = ret[len(ret)-tailLen:]
		}
		trimmed := trimRightByte(lastPossiblyIndentLine, '\t')
		if len(trimmed) != 1 || trimmed[0] != '\n' {
			return
		}

		rtrimLength := lineTabs
		for rtrimLength+2 <= len(ret) && ret[len(ret)-(rtrimLength+2)] == '\n' {
			rtrimLength++
		}
		if rtrimLength > len(ret) {
			ret = ret[:0]
		} else {
			ret = ret[:len(ret)-rtrimLength]
		}
		appendTabs(indentLevel)
	}

	cursor := tok.Tokenize(sql)

	for {
		token, ok := cursor.Next(TokenWhitespace)
		if !ok {
			break
		}

		prevNonWS, hasPrevNonWS := cursor.SubCursor().Previous(TokenWhitespace)
		tokenValueUpper := asciiUpper(token.Value())
		hasUpper := true
		if hasPrevNonWS && prevNonWS.Value() == "." {
			hasUpper = false
		}

		highlighted := h.HighlightToken(token.Type(), token.Value())

		if increaseSpecialIndent {
			indentLevel++
			increaseSpecialIndent = false
			indentTypes = append(indentTypes, indentTypeSpecial)
		}

		if increaseBlockIndent {
			indentLevel++
			increaseBlockIndent = false
			indentTypes = append(indentTypes, indentTypeBlock)
		}

		if newline {
			ret = trimRightByte(ret, ' ')
			if hasPrevNonWS && prevNonWS.Value() == ";" {
				ret = append(ret, '\n')
			}
			ret = append(ret, '\n')
			appendTabs(indentLevel)
			newline = false
			addedNewline = true
		} else {
			addedNewline = false
		}

		// Display comments directly where they appear in the source.
		if token.IsOfType(TokenComment, TokenBlockComment) {
			if token.IsOfType(TokenBlockComment) {
				indentTabs := strings.Repeat("\t", min(max(indentLevel, 0), MaxIndentDepth))
				ret = trimRightBytes(ret, ' ', '\t')
				ret = append(ret, '\n')
				ret = append(ret, indentTabs...)
				highlighted = strings.ReplaceAll(highlighted, "\n", "\n"+indentTabs)
			}
			ret = append(ret, highlighted...)
			newline = true
			continue
		}

		if inlineParentheses {
			if token.Value() == ")" {
				ret = trimRightByte(ret, ' ')
				if inlineIndented {
					decreaseIndentationLevel()
					ret = trimRightByte(ret, ' ')
					ret = append(ret, '\n')
					appendTabs(indentLevel)
				}
				inlineParentheses = false
				ret = append(ret, highlighted...)
				ret = append(ret, ' ')
				continue
			}

			if token.Value() == "," && inlineCount >= 30 {
				inlineCount = 0
				newline = true
			}

			inlineCount += len(token.Value())
		}

		switch {
		case token.Value() == "(":
			length := 0
			subCursor := cursor.SubCursor()
			for range 250 {
				next, hasNext := subCursor.Next(TokenWhitespace)
				if !hasNext {
					break
				}
				if next.Value() == ")" {
					inlineParentheses = true
					inlineCount = 0
					inlineIndented = false
					break
				}
				if next.Value() == ";" || next.Value() == "(" {
					break
				}
				if next.IsOfType(
					TokenReservedToplevel,
					TokenReservedNewline,
					TokenComment,
					TokenBlockComment,
				) {
					break
				}
				length += len(next.Value())
			}

			if inlineParentheses && length > 30 {
				increaseBlockIndent = true
				inlineIndented = true
				newline = true
			}

			prevTok, hasPrevTok := cursor.SubCursor().Previous()
			if hasPrevTok && !prevTok.IsOfType(TokenWhitespace) {
				ret = trimRightByte(ret, ' ')
			}

			if !inlineParentheses {
				increaseBlockIndent = true
				newline = true
			}

		case token.Value() == ")":
			ret = trimRightByte(ret, ' ')
			for len(indentTypes) > 0 && indentTypes[len(indentTypes)-1] == indentTypeSpecial {
				decreaseIndentationLevel()
			}
			decreaseIndentationLevel()
			if indentLevel < 0 {
				indentLevel = 0
				ret = append(ret, h.HighlightError(token.Value())...)
				continue
			}
			appendNewLineIfNotAdded()

		case token.IsOfType(TokenReservedToplevel):
			increaseSpecialIndent = true
			if len(indentTypes) > 0 && indentTypes[len(indentTypes)-1] == indentTypeSpecial {
				decreaseIndentationLevel()
			}
			newline = true
			appendNewLineIfNotAdded()
			if token.HasExtraWhitespace() {
				highlighted = collapseASCIISpace(highlighted)
			}
			if hasUpper && tokenValueUpper == "LIMIT" && !inlineParentheses {
				clauseLimit = true
			}

		case token.Value() == ";":
			if len(indentTypes) > 0 && indentTypes[len(indentTypes)-1] == indentTypeSpecial {
				decreaseIndentationLevel()
			}
			newline = true

		case hasUpper && tokenValueUpper == "CASE":
			increaseBlockIndent = true

		case hasUpper && tokenValueUpper == "BEGIN":
			newline = true
			increaseBlockIndent = true

		case hasUpper && tokenValueUpper == "LOOP":
			if hasPrevNonWS && asciiUpper(prevNonWS.Value()) != "END" {
				newline = true
				increaseBlockIndent = true
			}

		case hasUpper && (tokenValueUpper == "WHEN" || tokenValueUpper == "THEN" || tokenValueUpper == "ELSE" || tokenValueUpper == "END"):
			if tokenValueUpper != "THEN" {
				decreaseIndentationLevel()
				if hasPrevNonWS && asciiUpper(prevNonWS.Value()) != "CASE" {
					appendNewLineIfNotAdded()
				}
			}
			if tokenValueUpper == "THEN" || tokenValueUpper == "ELSE" {
				newline = true
				increaseBlockIndent = true
			}

		case clauseLimit && token.Value() != "," && !token.IsOfType(TokenNumber, TokenWhitespace):
			clauseLimit = false

		case token.Value() == "," && !inlineParentheses:
			if clauseLimit {
				newline = false
				clauseLimit = false
			} else {
				newline = true
			}

		case token.IsOfType(TokenReservedNewline):
			appendNewLineIfNotAdded()
			if token.HasExtraWhitespace() {
				highlighted = collapseASCIISpace(highlighted)
			}

		case token.IsOfType(TokenBoundary):
			if hasPrevNonWS && prevNonWS.IsOfType(TokenBoundary) {
				prevTok, hasPrevTok := cursor.SubCursor().Previous()
				if hasPrevTok && !prevTok.IsOfType(TokenWhitespace) {
					ret = trimRightByte(ret, ' ')
				}
			}
		}

		if token.Value() == "." || token.Value() == "," || token.Value() == ";" {
			ret = trimRightByte(ret, ' ')
		}

		ret = append(ret, highlighted...)
		ret = append(ret, ' ')

		if token.Value() == "(" || token.Value() == "." {
			ret = trimRightByte(ret, ' ')
		}

		// Keep unary minus attached to a following numeric literal.
		if token.Value() != "-" {
			continue
		}
		nextNonWS, hasNextNonWS := cursor.SubCursor().Next(TokenWhitespace)
		if !hasNextNonWS || !nextNonWS.IsOfType(TokenNumber) {
			continue
		}
		prev, hasPrev := cursor.SubCursor().Previous(TokenWhitespace)
		if !hasPrev {
			continue
		}
		if prev.IsOfType(TokenQuote, TokenBacktickQuote, TokenWord, TokenNumber) {
			continue
		}
		ret = trimRightByte(ret, ' ')
	}

	if slices.Contains(indentTypes, indentTypeBlock) {
		ret = trimRightByte(ret, ' ')
		ret = append(ret, h.HighlightErrorMessage("WARNING: unclosed parentheses or section")...)
	}

	formatted := phpTrim(strings.ReplaceAll(string(ret), "\t", indent))
	return h.Output(formatted)
}

// Highlight adds syntax highlighting to sql while preserving all original
// whitespace, matching PHP's SqlFormatter::highlight().
func (f *Formatter) Highlight(sql string) string {
	h := f.effectiveHighlighter()
	tok := f.effectiveTokenizer()
	cursor := tok.Tokenize(sql)

	var b strings.Builder
	b.Grow(len(sql) * 2)
	for {
		token, ok := cursor.Next()
		if !ok {
			break
		}
		b.WriteString(h.HighlightToken(token.Type(), token.Value()))
	}
	return h.Output(b.String())
}

// Compress strips all comments and collapses runs of whitespace to single
// spaces, matching PHP's SqlFormatter::compress().
func (f *Formatter) Compress(sql string) string {
	return f.effectiveTokenizer().compress(sql)
}

// Compress strips all comments and collapses runs of whitespace to single
// spaces using a default tokenizer (PHP's SqlFormatter::compress()).
func Compress(sql string) string {
	return (&Tokenizer{}).compress(sql)
}

func (t *Tokenizer) compress(sql string) string {
	cursor := t.Tokenize(sql)
	var b strings.Builder
	b.Grow(len(sql))

	whitespace := true
	for {
		token, ok := cursor.Next()
		if !ok {
			break
		}

		if token.IsOfType(TokenComment, TokenBlockComment) {
			continue
		}

		val := token.Value()
		if token.IsOfType(TokenReserved, TokenReservedNewline, TokenReservedToplevel) {
			val = collapseASCIISpace(val)
		}

		if token.IsOfType(TokenWhitespace) {
			if whitespace {
				continue
			}
			whitespace = true
			val = " "
		} else {
			whitespace = false
		}

		b.WriteString(val)
	}

	return phpRTrim(b.String())
}

func (f *Formatter) effectiveHighlighter() Highlighter {
	if f == nil || f.highlighter == nil {
		return NewHTMLHighlighter()
	}
	return f.highlighter
}

func (f *Formatter) effectiveTokenizer() *Tokenizer {
	if f == nil || f.tokenizer == nil {
		return NewTokenizer()
	}
	return f.tokenizer
}

func trimRightByte(b []byte, ch byte) []byte {
	for len(b) > 0 && b[len(b)-1] == ch {
		b = b[:len(b)-1]
	}
	return b
}

func trimRightBytes(b []byte, ch1, ch2 byte) []byte {
	for len(b) > 0 && (b[len(b)-1] == ch1 || b[len(b)-1] == ch2) {
		b = b[:len(b)-1]
	}
	return b
}

// collapseASCIISpace replaces every run of PCRE2 \s bytes with a single ' ',
// matching PHP's preg_replace('/\s+/', ' ', $s).
func collapseASCIISpace(s string) string {
	needsCollapse := false
	inSpace := false
	for i := 0; i < len(s); i++ {
		if isASCIISpace(s[i]) {
			if s[i] != ' ' || inSpace {
				needsCollapse = true
				break
			}
			inSpace = true
		} else {
			inSpace = false
		}
	}
	if !needsCollapse {
		return s
	}

	var b strings.Builder
	b.Grow(len(s))
	inSpace = false
	for i := 0; i < len(s); i++ {
		if isASCIISpace(s[i]) {
			if !inSpace {
				b.WriteByte(' ')
				inSpace = true
			}
		} else {
			b.WriteByte(s[i])
			inSpace = false
		}
	}
	return b.String()
}
