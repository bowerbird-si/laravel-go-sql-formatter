package sqlformatter_test

import (
	"encoding/hex"
	"os"
	"regexp"
	"strings"
	"testing"

	sqlformatter "github.com/bowerbird-si/laravel-go-sql-formatter"
)

func collectTokens(c *sqlformatter.Cursor) []sqlformatter.Token {
	var out []sqlformatter.Token
	for {
		tok, ok := c.Next()
		if !ok {
			break
		}
		out = append(out, tok)
	}
	return out
}

func TestVersion(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("CHANGELOG.md")
	if err != nil {
		t.Fatal(err)
	}
	latest := regexp.MustCompile(`(?m)^## \[([0-9.]+)\]`).FindSubmatch(data)
	if len(latest) != 2 || string(latest[1]) != sqlformatter.Version {
		t.Fatalf("Version %q does not match the latest changelog entry", sqlformatter.Version)
	}
}

func TestTokenAndCursor(t *testing.T) {
	t.Parallel()

	tok := sqlformatter.NewToken(sqlformatter.TokenReservedToplevel, "ORDER\t BY")
	if tok.Type() != sqlformatter.TokenReservedToplevel {
		t.Fatalf("Type() = %v, want TokenReservedToplevel", tok.Type())
	}
	if tok.Value() != "ORDER\t BY" {
		t.Fatalf("Value() = %q", tok.Value())
	}
	if !tok.IsOfType(sqlformatter.TokenReserved, sqlformatter.TokenReservedToplevel) {
		t.Fatal("expected IsOfType to match TokenReservedToplevel")
	}
	if tok.IsOfType(sqlformatter.TokenWord) {
		t.Fatal("expected IsOfType not to match TokenWord")
	}
	if !tok.HasExtraWhitespace() {
		t.Fatal("expected HasExtraWhitespace to be true")
	}
	replaced := tok.WithValue("ORDER")
	if replaced.Value() != "ORDER" || replaced.HasExtraWhitespace() {
		t.Fatalf("unexpected WithValue result: %#v", replaced)
	}
	if sqlformatter.NewToken(sqlformatter.TokenWord, "a\rb").HasExtraWhitespace() {
		t.Fatal("HasExtraWhitespace must only check space, newline, and tab")
	}

	// TokenType.String covers all 12 constants plus unknown.
	for tt := sqlformatter.TokenWhitespace; tt <= sqlformatter.TokenVariable; tt++ {
		if tt.String() == "" || tt.String() == "unknown" {
			t.Fatalf("unexpected String() for TokenType(%d): %q", tt, tt.String())
		}
	}
	if sqlformatter.TokenType(99).String() != "unknown" {
		t.Fatalf("unexpected String() for invalid TokenType: %q", sqlformatter.TokenType(99).String())
	}

	// Cursor navigation and SubCursor independence.
	cursor := sqlformatter.Tokenize("SELECT 1")
	first, ok := cursor.Next()
	if !ok || first.Type() != sqlformatter.TokenReservedToplevel || first.Value() != "SELECT" {
		t.Fatalf("first = %#v, %v", first, ok)
	}
	sub := cursor.SubCursor()
	num, ok := sub.Next(sqlformatter.TokenWhitespace)
	if !ok || num.Type() != sqlformatter.TokenNumber || num.Value() != "1" {
		t.Fatalf("sub.Next(TokenWhitespace) = %#v, %v", num, ok)
	}
	// Original cursor must not have moved.
	ws, ok := cursor.Next()
	if !ok || ws.Type() != sqlformatter.TokenWhitespace {
		t.Fatalf("cursor.Next() = %#v, %v", ws, ok)
	}
	prev, ok := sub.Previous(sqlformatter.TokenWhitespace)
	if !ok || prev.Value() != "SELECT" {
		t.Fatalf("sub.Previous(TokenWhitespace) = %#v, %v", prev, ok)
	}
	if _, ok := sub.Previous(); ok {
		t.Fatal("expected Previous before start to return false")
	}
	// Nil cursor safety.
	var nilCursor *sqlformatter.Cursor
	if _, ok := nilCursor.Next(); ok {
		t.Fatal("nil cursor Next should return false")
	}
	if _, ok := nilCursor.Previous(); ok {
		t.Fatal("nil cursor Previous should return false")
	}
	if _, ok := nilCursor.SubCursor().Next(); ok {
		t.Fatal("nil cursor SubCursor Next should return false")
	}
}

func TestTokenizerEdgeCases(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		sql  string
		want []sqlformatter.Token
	}{
		{
			name: "empty",
			sql:  "",
			want: nil,
		},
		{
			name: "basic",
			sql:  "select 1",
			want: []sqlformatter.Token{
				sqlformatter.NewToken(sqlformatter.TokenReservedToplevel, "select"),
				sqlformatter.NewToken(sqlformatter.TokenWhitespace, " "),
				sqlformatter.NewToken(sqlformatter.TokenNumber, "1"),
			},
		},
		{
			name: "star_slash_boundary",
			sql:  "*/",
			want: []sqlformatter.Token{
				sqlformatter.NewToken(sqlformatter.TokenBoundary, "*"),
				sqlformatter.NewToken(sqlformatter.TokenBoundary, "/"),
			},
		},
		{
			name: "unclosed_quote",
			sql:  "'foo...",
			want: []sqlformatter.Token{
				sqlformatter.NewToken(sqlformatter.TokenQuote, "'foo..."),
			},
		},
		{
			name: "unclosed_block_comment",
			sql:  "/* foo...",
			want: []sqlformatter.Token{
				sqlformatter.NewToken(sqlformatter.TokenBlockComment, "/* foo..."),
			},
		},
		{
			name: "postgresql_json_operator",
			sql:  "select json #> null",
			want: []sqlformatter.Token{
				sqlformatter.NewToken(sqlformatter.TokenReservedToplevel, "select"),
				sqlformatter.NewToken(sqlformatter.TokenWhitespace, " "),
				sqlformatter.NewToken(sqlformatter.TokenWord, "json"),
				sqlformatter.NewToken(sqlformatter.TokenWhitespace, " "),
				sqlformatter.NewToken(sqlformatter.TokenBoundary, "#"),
				sqlformatter.NewToken(sqlformatter.TokenBoundary, ">"),
				sqlformatter.NewToken(sqlformatter.TokenWhitespace, " "),
				sqlformatter.NewToken(sqlformatter.TokenReserved, "null"),
			},
		},
		{
			name: "hex_and_binary_are_words_in_upstream",
			sql:  "0x1a 0b101",
			want: []sqlformatter.Token{
				sqlformatter.NewToken(sqlformatter.TokenWord, "0x1a"),
				sqlformatter.NewToken(sqlformatter.TokenWhitespace, " "),
				sqlformatter.NewToken(sqlformatter.TokenWord, "0b101"),
			},
		},
		{
			name: "number_decimal_backtrack",
			sql:  "123.45abc",
			want: []sqlformatter.Token{
				sqlformatter.NewToken(sqlformatter.TokenNumber, "123"),
				sqlformatter.NewToken(sqlformatter.TokenBoundary, "."),
				sqlformatter.NewToken(sqlformatter.TokenWord, "45abc"),
			},
		},
		{
			name: "number_followed_by_quote_is_word",
			sql:  "123'foo'",
			want: []sqlformatter.Token{
				sqlformatter.NewToken(sqlformatter.TokenWord, "123"),
				sqlformatter.NewToken(sqlformatter.TokenQuote, "'foo'"),
			},
		},
		{
			name: "character_set_lookbehind",
			sql:  "ALTER TABLE t CHARACTER SET utf8",
			want: []sqlformatter.Token{
				sqlformatter.NewToken(sqlformatter.TokenReservedToplevel, "ALTER TABLE"),
				sqlformatter.NewToken(sqlformatter.TokenWhitespace, " "),
				sqlformatter.NewToken(sqlformatter.TokenWord, "t"),
				sqlformatter.NewToken(sqlformatter.TokenWhitespace, " "),
				sqlformatter.NewToken(sqlformatter.TokenReserved, "CHARACTER"),
				sqlformatter.NewToken(sqlformatter.TokenWhitespace, " "),
				sqlformatter.NewToken(sqlformatter.TokenReserved, "SET"),
				sqlformatter.NewToken(sqlformatter.TokenWhitespace, " "),
				sqlformatter.NewToken(sqlformatter.TokenWord, "utf8"),
			},
		},
		{
			name: "variables_and_cast_boundary",
			sql:  ":foo @'bar' @`baz` @[qux] x::int",
			want: []sqlformatter.Token{
				sqlformatter.NewToken(sqlformatter.TokenVariable, ":foo"),
				sqlformatter.NewToken(sqlformatter.TokenWhitespace, " "),
				sqlformatter.NewToken(sqlformatter.TokenVariable, "@'bar'"),
				sqlformatter.NewToken(sqlformatter.TokenWhitespace, " "),
				sqlformatter.NewToken(sqlformatter.TokenVariable, "@`baz`"),
				sqlformatter.NewToken(sqlformatter.TokenWhitespace, " "),
				sqlformatter.NewToken(sqlformatter.TokenVariable, "@[qux]"),
				sqlformatter.NewToken(sqlformatter.TokenWhitespace, " "),
				sqlformatter.NewToken(sqlformatter.TokenWord, "x"),
				sqlformatter.NewToken(sqlformatter.TokenBoundary, "::"),
				sqlformatter.NewToken(sqlformatter.TokenReserved, "int"),
			},
		},
		{
			name: "tilde_star_boundary_vs_tilde_word",
			sql:  "a~*b c~d",
			want: []sqlformatter.Token{
				sqlformatter.NewToken(sqlformatter.TokenWord, "a"),
				sqlformatter.NewToken(sqlformatter.TokenBoundary, "~*"),
				sqlformatter.NewToken(sqlformatter.TokenWord, "b"),
				sqlformatter.NewToken(sqlformatter.TokenWhitespace, " "),
				sqlformatter.NewToken(sqlformatter.TokenWord, "c~d"),
			},
		},
	}

	tok := sqlformatter.NewTokenizer()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := collectTokens(tok.Tokenize(tc.sql))
			if len(got) != len(tc.want) {
				t.Fatalf("len(got) = %d, want %d\ngot:  %#v\nwant: %#v", len(got), len(tc.want), got, tc.want)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Fatalf("token[%d] = %#v, want %#v", i, got[i], tc.want[i])
				}
			}
		})
	}
}

func TestHighlightBinaryInvalidUTF8(t *testing.T) {
	t.Parallel()

	raw, err := hex.DecodeString("ed180e98a47a45b3bdd304b798bc5797")
	if err != nil {
		t.Fatal(err)
	}
	wantBin, err := hex.DecodeString("180e7a450457")
	if err != nil {
		t.Fatal(err)
	}

	sql := `SELECT "` + string(raw) + `" AS BINARY`
	want := `<pre style="color: black; background-color: white;">` +
		`<span style="font-weight:bold;">SELECT</span> <span style="color: blue;">` +
		`&quot;` + string(wantBin) + `&quot;` +
		`</span> <span style="font-weight:bold;">AS</span> <span style="font-weight:bold;">BINARY</span></pre>`

	f := sqlformatter.New(sqlformatter.NewHTMLHighlighter())
	if got := f.Highlight(sql); got != want {
		t.Fatalf("Highlight binary mismatch:\ngot:  %x (%q)\nwant: %x (%q)", got, got, want, want)
	}
}

func TestHTMLHighlighterOptionsAndEscaping(t *testing.T) {
	t.Parallel()

	hNoPre := sqlformatter.NewHTMLHighlighter(sqlformatter.WithUsePre(false))
	if hNoPre.UsePre() {
		t.Fatal("expected UsePre() == false")
	}
	fNoPre := sqlformatter.New(hNoPre)
	if got, want := fNoPre.Highlight("test"), `<span style="color: #333;">test</span>`; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}

	hPre := sqlformatter.NewHTMLHighlighter(sqlformatter.WithUsePre(true))
	if !hPre.UsePre() {
		t.Fatal("expected UsePre() == true")
	}
	fPre := sqlformatter.New(hPre)
	wantPre := `<pre style="color: black; background-color: white;"><span style="color: #333;">test</span></pre>`
	if got := fPre.Highlight("test"); got != wantPre {
		t.Fatalf("got %q, want %q", got, wantPre)
	}

	// Verify XSS characters and HTML 4.01 named entities match PHP htmlentities(ENT_COMPAT | ENT_IGNORE).
	xssSQL := `SELECT '<script>"&é€</script>'`
	gotXSS := fNoPre.Highlight(xssSQL)
	wantXSS := `<span style="font-weight:bold;">SELECT</span> <span style="color: blue;">'&lt;script&gt;&quot;&amp;&eacute;&euro;&lt;/script&gt;'</span>`
	if gotXSS != wantXSS {
		t.Fatalf("XSS/entity escaping mismatch:\ngot:  %q\nwant: %q", gotXSS, wantXSS)
	}

	// Custom attributes override only specified keys.
	hCustom := sqlformatter.NewHTMLHighlighter(
		sqlformatter.WithHTMLAttributes(map[string]string{
			sqlformatter.HighlightReserved: `class="kw"`,
		}),
		sqlformatter.WithHTMLAttribute(sqlformatter.HighlightPre, `class="sql"`),
	)
	if attr, ok := hCustom.Attributes(sqlformatter.TokenReserved); !ok || attr != `class="kw"` {
		t.Fatalf("Attributes(TokenReserved) = (%q, %v)", attr, ok)
	}
	if _, ok := hCustom.Attributes(sqlformatter.TokenWhitespace); ok {
		t.Fatal("expected Attributes(TokenWhitespace) to return false")
	}
	gotCustom := sqlformatter.New(hCustom).Highlight("SELECT 1")
	wantCustom := `<pre class="sql"><span class="kw">SELECT</span> <span style="color: green;">1</span></pre>`
	if gotCustom != wantCustom {
		t.Fatalf("got %q, want %q", gotCustom, wantCustom)
	}
}

func TestCLIHighlighterOptions(t *testing.T) {
	t.Parallel()

	h := sqlformatter.NewCLIHighlighter(
		sqlformatter.WithEscapeSequences(map[string]string{
			sqlformatter.HighlightReserved: "\x1b[33m",
		}),
		sqlformatter.WithEscapeSequence(sqlformatter.HighlightNumber, "\x1b[36m"),
	)
	got := sqlformatter.New(h).Highlight("SELECT 1")
	want := "\x1b[33mSELECT\x1b[0m \x1b[36m1\x1b[0m\n"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestCustomHighlighter(t *testing.T) {
	t.Parallel()

	f := sqlformatter.New(customTagHighlighter{})
	if f.Highlighter() == nil {
		t.Fatal("expected non-nil Highlighter()")
	}
	if got, want := f.Highlight("SELECT 1"), "[5:SELECT][0: ][10:1]!"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

type customTagHighlighter struct{}

func (customTagHighlighter) HighlightToken(t sqlformatter.TokenType, v string) string {
	return "[" + itoa(int(t)) + ":" + v + "]"
}

func (customTagHighlighter) HighlightError(v string) string        { return "[ERR:" + v + "]" }
func (customTagHighlighter) HighlightErrorMessage(v string) string { return "[MSG:" + v + "]" }
func (customTagHighlighter) Output(s string) string                { return s + "!" }

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}

func TestFormatLongConcatLinearTime(t *testing.T) {
	t.Parallel()

	const count = 20_000
	parts := make([]string, count)
	for i := range count {
		parts[i] = "cast('foo" + itoa(i) + "' as blob)"
	}

	inConcat := "concat(" + strings.Join(parts, ", ") + ")"
	outConcat := "concat(\n      " + strings.Join(parts, ",\n      ") + "\n    )"

	sql := "select iif(" + inConcat + " = " + inConcat + ", 10, 20) x"
	want := "select\n  iif(\n    " + outConcat + " = " + outConcat + ",\n    10,\n    20\n  ) x"

	f := sqlformatter.New(sqlformatter.NewNullHighlighter())
	got := f.Format(sql)
	if got != want {
		t.Fatalf("Format long concat mismatch (got len %d, want len %d)", len(got), len(want))
	}
}

func TestFormatWithIndentAndMalformedInputsDoNotPanic(t *testing.T) {
	t.Parallel()

	f := sqlformatter.New(sqlformatter.NewNullHighlighter())
	if got, want := f.FormatWithIndent("SELECT a FROM t", "    "), "SELECT\n    a\nFROM\n    t"; got != want {
		t.Fatalf("FormatWithIndent:\ngot:  %q\nwant: %q", got, want)
	}

	// Inputs that trigger negative indent depth or unclosed delimiters must never panic.
	malformed := []string{
		")",
		")))",
		"-- c\n)",
		"SELECT 1;\nEND",
		"END WHEN ELSE ) (",
		"/* unclosed",
		"'unclosed\\",
		"`unclosed``",
		"[unclosed]]",
		"SELECT (1",
	}
	formatters := []*sqlformatter.Formatter{
		sqlformatter.New(nil),
		sqlformatter.New(sqlformatter.NewNullHighlighter()),
		sqlformatter.New(sqlformatter.NewCLIHighlighter()),
		sqlformatter.New(sqlformatter.NewHTMLHighlighter(sqlformatter.WithUsePre(false))),
	}
	for _, fm := range formatters {
		for _, sql := range malformed {
			_ = fm.Format(sql)
			_ = fm.Highlight(sql)
			_ = fm.Compress(sql)
		}
	}
}

func TestIndentationIsCapped(t *testing.T) {
	t.Parallel()

	const depth = 300
	sql := "SELECT " + strings.Repeat("(", depth) + "1" + strings.Repeat(")", depth)
	tabs := func(level int) string {
		if level > sqlformatter.MaxIndentDepth {
			level = sqlformatter.MaxIndentDepth
		}
		return strings.Repeat("\t", level)
	}

	// Every line of the opening half is indented one level more than the one before, up to the cap;
	// the closing half steps back through the same levels. The innermost "(1)" stays inline.
	var want strings.Builder
	want.WriteString("SELECT")
	for level := 1; level < depth; level++ {
		want.WriteString("\n" + tabs(level) + "(")
	}
	want.WriteString("\n" + tabs(depth) + "(1)")
	for level := depth - 1; level >= 1; level-- {
		want.WriteString("\n" + tabs(level) + ")")
	}

	f := sqlformatter.New(sqlformatter.NewNullHighlighter())
	got := f.FormatWithIndent(sql, "\t")
	if got != want.String() {
		t.Fatalf("Format capped indentation mismatch (got len %d, want len %d)", len(got), want.Len())
	}
	// PHP's output here has about depth² indentation bytes; this one grows linearly with the input.
	if bound := (2*depth + 1) * (sqlformatter.MaxIndentDepth + 3); len(got) > bound {
		t.Fatalf("Format returned %d bytes, more than %d", len(got), bound)
	}
}

func TestStrayTokenAfterStatementReturnsText(t *testing.T) {
	t.Parallel()

	// PHP 8 throws ValueError for each of these but the last: the stray token lowers the indentation
	// below zero right after a newline. The fixtures record that; the port keeps the text formatted
	// so far and marks the stray token as it does for every unmatched token. Without the newline
	// before it ("a)") the stray token is on the current line and PHP does not throw either.
	plain := sqlformatter.New(sqlformatter.NewNullHighlighter())
	cli := sqlformatter.New(sqlformatter.NewCLIHighlighter())
	htmlNoPre := sqlformatter.New(sqlformatter.NewHTMLHighlighter(sqlformatter.WithUsePre(false)))
	for _, tc := range []struct{ name, got, want string }{
		{"a;)", plain.Format("a;)"), "a;\n\n)"},
		{"a)", plain.Format("a)"), "a)"},
		{"SELECT a; ELSE b", plain.Format("SELECT a; ELSE b"), "SELECT\n  a;\n\nELSE\nb WARNING: unclosed parentheses or section"},
		{"SELECT 1; )", htmlNoPre.Format("SELECT 1; )"), "<span style=\"font-weight:bold;\">SELECT</span>\n  <span style=\"color: green;\">1</span><span >;</span>\n\n\n<span style=\"background-color: red;\">)</span>"},
		{"x; END LOOP", cli.Format("x; END LOOP"), "x\x1b[0m;\x1b[0m\n\n\x1b[37mEND\x1b[0m LOOP\x1b[0m\n"},
	} {
		if tc.got != tc.want {
			t.Errorf("%s:\ngot:  %q\nwant: %q", tc.name, tc.got, tc.want)
		}
	}
}

func TestClosingQuoteTakesFinalNewline(t *testing.T) {
	t.Parallel()

	// In the upstream patterns `$` also matches before a final newline, so the closing quote is
	// followed by the newline inside the token.
	for _, tc := range []struct {
		sql      string
		wantType sqlformatter.TokenType
		want     string
	}{
		{"SELECT 'a'\n", sqlformatter.TokenQuote, "'a'\n"},
		{"SELECT \"a\"\n", sqlformatter.TokenQuote, "\"a\"\n"},
		{"SELECT `a`\n", sqlformatter.TokenBacktickQuote, "`a`\n"},
		{"SELECT [a]\n", sqlformatter.TokenBacktickQuote, "[a]\n"},
		{"SELECT @'a'\n", sqlformatter.TokenVariable, "@'a'\n"},
	} {
		tokens := collectTokens(sqlformatter.Tokenize(tc.sql))
		last := tokens[len(tokens)-1]
		if last.Type() != tc.wantType || last.Value() != tc.want {
			t.Errorf("%q: last token = (%v, %q), want (%v, %q)", tc.sql, last.Type(), last.Value(), tc.wantType, tc.want)
		}
	}

	// Any other trailing byte leaves the quote closed and the whitespace a token of its own.
	for _, tc := range []struct{ sql, quote, trailing string }{
		{"SELECT 'a' \n", "'a'", " \n"},
		{"SELECT 'a'\n\n", "'a'", "\n\n"},
		{"SELECT 'a'\r\n", "'a'", "\r\n"},
	} {
		tokens := collectTokens(sqlformatter.Tokenize(tc.sql))
		quote, ws := tokens[len(tokens)-2], tokens[len(tokens)-1]
		if quote.Type() != sqlformatter.TokenQuote || quote.Value() != tc.quote ||
			ws.Type() != sqlformatter.TokenWhitespace || ws.Value() != tc.trailing {
			t.Errorf("%q: last tokens = (%v, %q), (%v, %q)", tc.sql, quote.Type(), quote.Value(), ws.Type(), ws.Value())
		}
	}
}

func TestHTMLHighlighterEscapesErrorValues(t *testing.T) {
	t.Parallel()

	// PHP's HtmlHighlighter::highlightError() puts its value into the span unescaped. This port
	// escapes it like every other token: the fixture records PHP's output, differences.json this one.
	h := sqlformatter.NewHTMLHighlighter()
	custom := sqlformatter.NewHTMLHighlighter(sqlformatter.WithHTMLAttribute(sqlformatter.HighlightError, `class="x"`))
	for _, tc := range []struct{ name, got, want string }{
		{"error", h.HighlightError(`<img src=x onerror=alert(1)> & "q"`), "\n<span style=\"background-color: red;\">&lt;img src=x onerror=alert(1)&gt; &amp; &quot;q&quot;</span>"},
		{"message", h.HighlightErrorMessage("a <b> & c"), "\n<span style=\"background-color: red;\">a &lt;b&gt; &amp; c</span>"},
		{"the ) Formatter.Format passes", h.HighlightError(")"), "\n<span style=\"background-color: red;\">)</span>"},
		{"custom attribute", custom.HighlightError("<b>"), "\n<span class=\"x\">&lt;b&gt;</span>"},
	} {
		if tc.got != tc.want {
			t.Errorf("%s:\ngot:  %q\nwant: %q", tc.name, tc.got, tc.want)
		}
	}
}
