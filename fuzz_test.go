package sqlformatter_test

import (
	"strings"
	"testing"
	"unicode/utf8"

	sqlformatter "github.com/bowerbird-si/laravel-go-sql-formatter"
)

func seedSQLCorpus(f *testing.F) {
	seeds := []string{
		"",
		"SELECT 1",
		"SELECT a, b FROM tbl WHERE x = 'hello''world' AND y >= -42.5 ORDER BY a DESC LIMIT 5, 10;",
		"-- line comment\nSELECT /* block\ncomment */ `col`, [col2] FROM t # hash comment\nWHERE j #> '{a}' AND s ~* 're';",
		"SELECT CASE WHEN a = 1 THEN 'one' ELSE 'other' END FROM t",
		"SELECT (SELECT 1))",
		"SELECT ((1)",
		"SELECT '<script>\"&é€</script>'",
		"SELECT \"\xed\x18\x0e\x98\xa4zE\xb3\xbd\xd3\x04\xb7\x98\xbcW\x97\" AS BINARY",
		"ALTER TABLE t CHARACTER SET utf8mb4",
		"SELECT :param, @var, @`quoted`, :'str', x::int FROM t",
		"/* unclosed",
		"'unclosed\\",
		"-- c\n)",
		"SELECT 1;\nEND",
	}
	for _, s := range seeds {
		f.Add(s)
	}
}

func FuzzTokenize(f *testing.F) {
	seedSQLCorpus(f)
	tok := sqlformatter.NewTokenizer()
	f.Fuzz(func(t *testing.T, sql string) {
		if len(sql) > 64*1024 {
			return
		}
		cursor := tok.Tokenize(sql)
		var rebuilt strings.Builder
		rebuilt.Grow(len(sql))
		for {
			token, ok := cursor.Next()
			if !ok {
				break
			}
			if token.Value() == "" {
				t.Fatalf("empty token emitted for input %q", sql)
			}
			rebuilt.WriteString(token.Value())
		}
		if rebuilt.String() != sql {
			t.Fatalf("token concatenation does not equal input: len %d vs %d", rebuilt.Len(), len(sql))
		}
	})
}

func FuzzFormat(f *testing.F) {
	seedSQLCorpus(f)
	nullFmt := sqlformatter.New(sqlformatter.NewNullHighlighter())
	htmlFmt := sqlformatter.New(sqlformatter.NewHTMLHighlighter())
	cliFmt := sqlformatter.New(sqlformatter.NewCLIHighlighter())
	f.Fuzz(func(t *testing.T, sql string) {
		if len(sql) > 32*1024 {
			return
		}
		_ = nullFmt.Format(sql)
		htmlOut := htmlFmt.Format(sql)
		if !utf8.ValidString(htmlOut) {
			t.Fatalf("HTML formatted output contains invalid UTF-8 for input %x", sql)
		}
		_ = cliFmt.Format(sql)
	})
}

func FuzzHighlightHTML(f *testing.F) {
	seedSQLCorpus(f)
	htmlFmt := sqlformatter.New(sqlformatter.NewHTMLHighlighter(sqlformatter.WithUsePre(false)))
	f.Fuzz(func(t *testing.T, sql string) {
		if len(sql) > 32*1024 {
			return
		}
		out := htmlFmt.Highlight(sql)
		if !utf8.ValidString(out) {
			t.Fatalf("HTML highlighted output contains invalid UTF-8 for input %x", sql)
		}
		// Any <script tag from SQL input must be escaped by HTMLHighlighter.
		if strings.Contains(strings.ToLower(out), "<script") {
			t.Fatalf("unescaped <script in HTML output: %q", out)
		}
	})
}

func FuzzCompress(f *testing.F) {
	seedSQLCorpus(f)
	f.Fuzz(func(t *testing.T, sql string) {
		if len(sql) > 64*1024 {
			return
		}
		out := sqlformatter.Compress(sql)
		if len(out) > len(sql) {
			t.Fatalf("compressed output longer than input: %d > %d", len(out), len(sql))
		}
	})
}
