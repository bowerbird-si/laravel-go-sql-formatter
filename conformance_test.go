package sqlformatter_test

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	sqlformatter "github.com/bowerbird-si/laravel-go-sql-formatter"
)

type fixtureDoc struct {
	Group string            `json:"group"`
	Cases []conformanceCase `json:"cases"`
}

type conformanceCase struct {
	ID   string          `json:"id"`
	Fn   string          `json:"fn"`
	Args json.RawMessage `json:"args"`
	Out  json.RawMessage `json:"out"`
}

func loadFixtureGroup(t *testing.T, group string) []conformanceCase {
	t.Helper()
	path := filepath.Join("testdata", "conformance", "fixtures", group+".json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	var doc fixtureDoc
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("unmarshal %s: %v", path, err)
	}
	if len(doc.Cases) == 0 {
		t.Fatalf("%s has no cases", path)
	}
	return doc.Cases
}

type tokenJSON struct {
	Type     int    `json:"type"`
	TypeName string `json:"type_name"`
	Value    string `json:"value"`
}

func resolveSQL(t *testing.T, sql string, sqlHex string) string {
	t.Helper()
	if sqlHex != "" {
		b, err := hex.DecodeString(sqlHex)
		if err != nil {
			t.Fatalf("decode sql_hex: %v", err)
		}
		return string(b)
	}
	return sql
}

func buildTestHighlighter(t *testing.T, kind string, htmlAttrs map[string]string, usePre *bool, escSeqs map[string]string) sqlformatter.Highlighter {
	t.Helper()
	if kind == "" {
		kind = "null"
	}
	switch kind {
	case "null":
		return sqlformatter.NewNullHighlighter()
	case "html":
		var opts []sqlformatter.HTMLOption
		if len(htmlAttrs) > 0 {
			opts = append(opts, sqlformatter.WithHTMLAttributes(htmlAttrs))
		}
		if usePre != nil {
			opts = append(opts, sqlformatter.WithUsePre(*usePre))
		}
		return sqlformatter.NewHTMLHighlighter(opts...)
	case "cli":
		var opts []sqlformatter.CLIOption
		if len(escSeqs) > 0 {
			opts = append(opts, sqlformatter.WithEscapeSequences(escSeqs))
		}
		return sqlformatter.NewCLIHighlighter(opts...)
	default:
		t.Fatalf("unknown highlighter kind %q", kind)
		return nil
	}
}

func assertStringOutput(t *testing.T, id, got string, binary bool, rawOut json.RawMessage) {
	t.Helper()
	if port, differs := portDifferences(t)[id]; differs {
		if got != port {
			t.Fatalf("%s:\ngot:  %q\nport output (differences.json): %q", id, got, port)
		}
		return
	}
	if binary {
		var want struct {
			OutputHex string `json:"output_hex"`
		}
		if err := json.Unmarshal(rawOut, &want); err != nil {
			t.Fatalf("%s: unmarshal binary out: %v", id, err)
		}
		gotHex := hex.EncodeToString([]byte(got))
		if gotHex != want.OutputHex {
			t.Fatalf("%s:\ngot hex:  %s\nwant hex: %s", id, gotHex, want.OutputHex)
		}
		return
	}
	var want struct {
		Output string `json:"output"`
	}
	if err := json.Unmarshal(rawOut, &want); err != nil {
		t.Fatalf("%s: unmarshal out: %v", id, err)
	}
	if got != want.Output {
		t.Fatalf("%s:\ngot:  %q\nwant: %q", id, got, want.Output)
	}
}

// portDifferences reads testdata/conformance/fixtures/differences.json: the port's output for
// the cases where it differs from PHP on purpose.
func portDifferences(t *testing.T) map[string]string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "conformance", "fixtures", "differences.json"))
	if err != nil {
		t.Fatalf("read differences.json: %v", err)
	}
	var doc struct {
		Cases []struct {
			ID     string `json:"id"`
			Output string `json:"output"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("unmarshal differences.json: %v", err)
	}
	out := make(map[string]string, len(doc.Cases))
	for _, c := range doc.Cases {
		out[c.ID] = c.Output
	}
	return out
}

// capIndentation caps the leading indentation of every line at MaxIndentDepth indent strings:
// what this port emits where PHP writes the full nesting depth (formatter.format_deep_nesting).
func capIndentation(php, indent string) string {
	if indent == "" {
		return php
	}
	lines := strings.Split(php, "\n")
	for i, line := range lines {
		depth := 0
		for strings.HasPrefix(line, indent) {
			line = line[len(indent):]
			depth++
		}
		if depth > sqlformatter.MaxIndentDepth {
			depth = sqlformatter.MaxIndentDepth
		}
		lines[i] = strings.Repeat(indent, depth) + line
	}
	return strings.Join(lines, "\n")
}

func TestEveryListedDifferenceIsADifference(t *testing.T) {
	t.Parallel()

	differences := portDifferences(t)
	for _, group := range []string{"tokenizer", "format", "highlight", "compress", "highlighters"} {
		for _, tc := range loadFixtureGroup(t, group) {
			port, listed := differences[tc.ID]
			if !listed {
				continue
			}
			delete(differences, tc.ID)
			var php struct {
				Output string `json:"output"`
			}
			if err := json.Unmarshal(tc.Out, &php); err == nil && php.Output != "" && php.Output == port {
				t.Errorf("%s: PHP and the port agree, so it does not belong in differences.json", tc.ID)
			}
		}
	}
	for id := range differences {
		t.Errorf("differences.json names the unknown case %s", id)
	}
}

func TestConformanceTokenizer(t *testing.T) {
	t.Parallel()
	cases := loadFixtureGroup(t, "tokenizer")
	tok := sqlformatter.NewTokenizer()

	for _, tc := range cases {
		t.Run(tc.ID, func(t *testing.T) {
			t.Parallel()
			switch tc.Fn {
			case "tokenizer.tokenize":
				var args struct {
					SQL    string `json:"sql"`
					SQLHex string `json:"sql_hex"`
				}
				if err := json.Unmarshal(tc.Args, &args); err != nil {
					t.Fatalf("unmarshal args: %v", err)
				}
				var want struct {
					Tokens []tokenJSON `json:"tokens"`
				}
				if err := json.Unmarshal(tc.Out, &want); err != nil {
					t.Fatalf("unmarshal out: %v", err)
				}
				got := collectTokens(tok.Tokenize(resolveSQL(t, args.SQL, args.SQLHex)))
				if len(got) != len(want.Tokens) {
					t.Fatalf("token count = %d, want %d\ngot:  %#v\nwant: %#v", len(got), len(want.Tokens), got, want.Tokens)
				}
				for i, w := range want.Tokens {
					g := got[i]
					if int(g.Type()) != w.Type || g.Type().String() != w.TypeName || g.Value() != w.Value {
						t.Fatalf("token[%d] = (%d, %q, %q), want (%d, %q, %q)",
							i, g.Type(), g.Type().String(), g.Value(), w.Type, w.TypeName, w.Value)
					}
				}

			case "token.methods":
				var args struct {
					Type       int     `json:"type"`
					Value      string  `json:"value"`
					CheckTypes []int   `json:"check_types"`
					WithValue  *string `json:"with_value"`
				}
				if err := json.Unmarshal(tc.Args, &args); err != nil {
					t.Fatalf("unmarshal args: %v", err)
				}
				var want struct {
					Type               int    `json:"type"`
					Value              string `json:"value"`
					IsOfType           bool   `json:"is_of_type"`
					HasExtraWhitespace bool   `json:"has_extra_whitespace"`
					WithValue          *struct {
						Type  int    `json:"type"`
						Value string `json:"value"`
					} `json:"with_value"`
				}
				if err := json.Unmarshal(tc.Out, &want); err != nil {
					t.Fatalf("unmarshal out: %v", err)
				}
				token := sqlformatter.NewToken(sqlformatter.TokenType(args.Type), args.Value)
				checkTypes := make([]sqlformatter.TokenType, len(args.CheckTypes))
				for i, ct := range args.CheckTypes {
					checkTypes[i] = sqlformatter.TokenType(ct)
				}
				if int(token.Type()) != want.Type || token.Value() != want.Value {
					t.Fatalf("token = (%d, %q), want (%d, %q)", token.Type(), token.Value(), want.Type, want.Value)
				}
				if got := token.IsOfType(checkTypes...); got != want.IsOfType {
					t.Fatalf("IsOfType = %v, want %v", got, want.IsOfType)
				}
				if got := token.HasExtraWhitespace(); got != want.HasExtraWhitespace {
					t.Fatalf("HasExtraWhitespace = %v, want %v", got, want.HasExtraWhitespace)
				}
				if args.WithValue != nil {
					rep := token.WithValue(*args.WithValue)
					if want.WithValue == nil || int(rep.Type()) != want.WithValue.Type || rep.Value() != want.WithValue.Value {
						t.Fatalf("WithValue = (%d, %q), want %#v", rep.Type(), rep.Value(), want.WithValue)
					}
				}

			case "cursor.navigation":
				var args struct {
					SQL string `json:"sql"`
					Ops []struct {
						Op     string `json:"op"`
						Except *int   `json:"except"`
					} `json:"ops"`
				}
				if err := json.Unmarshal(tc.Args, &args); err != nil {
					t.Fatalf("unmarshal args: %v", err)
				}
				var want struct {
					Steps []*tokenJSON `json:"steps"`
				}
				if err := json.Unmarshal(tc.Out, &want); err != nil {
					t.Fatalf("unmarshal out: %v", err)
				}
				cursor := tok.Tokenize(args.SQL)
				if len(args.Ops) != len(want.Steps) {
					t.Fatalf("ops len %d != steps len %d", len(args.Ops), len(want.Steps))
				}
				for i, op := range args.Ops {
					var except []sqlformatter.TokenType
					if op.Except != nil {
						except = []sqlformatter.TokenType{sqlformatter.TokenType(*op.Except)}
					}
					var gotTok sqlformatter.Token
					var ok bool
					switch op.Op {
					case "next":
						gotTok, ok = cursor.Next(except...)
					case "previous":
						gotTok, ok = cursor.Previous(except...)
					case "sub_next":
						gotTok, ok = cursor.SubCursor().Next(except...)
					case "sub_previous":
						gotTok, ok = cursor.SubCursor().Previous(except...)
					default:
						t.Fatalf("unknown cursor op %q", op.Op)
					}
					w := want.Steps[i]
					if w == nil {
						if ok {
							t.Fatalf("step %d (%s): got %#v, want nil", i, op.Op, gotTok)
						}
						continue
					}
					if !ok || int(gotTok.Type()) != w.Type || gotTok.Type().String() != w.TypeName || gotTok.Value() != w.Value {
						t.Fatalf("step %d (%s): got (%v, %d, %q), want (%d, %q)", i, op.Op, ok, gotTok.Type(), gotTok.Value(), w.Type, w.Value)
					}
				}

			default:
				t.Fatalf("unexpected fn %q", tc.Fn)
			}
		})
	}
}

func TestConformanceFormat(t *testing.T) {
	t.Parallel()
	cases := loadFixtureGroup(t, "format")
	for _, tc := range cases {
		t.Run(tc.ID, func(t *testing.T) {
			t.Parallel()
			var args struct {
				SQL             string            `json:"sql"`
				SQLHex          string            `json:"sql_hex"`
				Indent          *string           `json:"indent"`
				Highlighter     string            `json:"highlighter"`
				HTMLAttributes  map[string]string `json:"html_attributes"`
				UsePre          *bool             `json:"use_pre"`
				EscapeSequences map[string]string `json:"escape_sequences"`
				BinaryOutput    bool              `json:"binary_output"`
			}
			if err := json.Unmarshal(tc.Args, &args); err != nil {
				t.Fatalf("unmarshal args: %v", err)
			}
			f := sqlformatter.New(buildTestHighlighter(t, args.Highlighter, args.HTMLAttributes, args.UsePre, args.EscapeSequences))
			sql := resolveSQL(t, args.SQL, args.SQLHex)
			var got string
			indent := sqlformatter.DefaultIndent
			if args.Indent != nil {
				indent = *args.Indent
				got = f.FormatWithIndent(sql, indent)
			} else {
				got = f.Format(sql)
			}

			// Where PHP 8 throws ValueError, the fixture records that and the port returns text
			// instead (formatter.format_stray_token_after_statement).
			var thrown struct {
				Exception string `json:"exception"`
			}
			if err := json.Unmarshal(tc.Out, &thrown); err != nil {
				t.Fatalf("%s: unmarshal out: %v", tc.ID, err)
			}
			if thrown.Exception != "" && thrown.Exception != "ValueError" {
				t.Fatalf("%s: the fixture records %s", tc.ID, thrown.Exception)
			}
			var php struct {
				Output string `json:"output"`
			}
			if err := json.Unmarshal(tc.Out, &php); err == nil && got == capIndentation(php.Output, indent) {
				// The case nested deeper than MaxIndentDepth.
				return
			}
			assertStringOutput(t, tc.ID, got, args.BinaryOutput, tc.Out)
		})
	}
}

func TestConformanceHighlight(t *testing.T) {
	t.Parallel()
	cases := loadFixtureGroup(t, "highlight")
	for _, tc := range cases {
		t.Run(tc.ID, func(t *testing.T) {
			t.Parallel()
			var args struct {
				SQL             string            `json:"sql"`
				SQLHex          string            `json:"sql_hex"`
				Highlighter     string            `json:"highlighter"`
				HTMLAttributes  map[string]string `json:"html_attributes"`
				UsePre          *bool             `json:"use_pre"`
				EscapeSequences map[string]string `json:"escape_sequences"`
				BinaryOutput    bool              `json:"binary_output"`
			}
			if err := json.Unmarshal(tc.Args, &args); err != nil {
				t.Fatalf("unmarshal args: %v", err)
			}
			f := sqlformatter.New(buildTestHighlighter(t, args.Highlighter, args.HTMLAttributes, args.UsePre, args.EscapeSequences))
			got := f.Highlight(resolveSQL(t, args.SQL, args.SQLHex))
			assertStringOutput(t, tc.ID, got, args.BinaryOutput, tc.Out)
		})
	}
}

func TestConformanceCompress(t *testing.T) {
	t.Parallel()
	cases := loadFixtureGroup(t, "compress")
	for _, tc := range cases {
		t.Run(tc.ID, func(t *testing.T) {
			t.Parallel()
			var args struct {
				SQL    string `json:"sql"`
				SQLHex string `json:"sql_hex"`
			}
			if err := json.Unmarshal(tc.Args, &args); err != nil {
				t.Fatalf("unmarshal args: %v", err)
			}
			got := sqlformatter.Compress(resolveSQL(t, args.SQL, args.SQLHex))
			assertStringOutput(t, tc.ID, got, false, tc.Out)
		})
	}
}

func TestConformanceHighlighters(t *testing.T) {
	t.Parallel()
	cases := loadFixtureGroup(t, "highlighters")
	for _, tc := range cases {
		t.Run(tc.ID, func(t *testing.T) {
			t.Parallel()
			var args struct {
				Method          string            `json:"method"`
				Type            int               `json:"type"`
				Value           string            `json:"value"`
				ValueHex        string            `json:"value_hex"`
				HTMLAttributes  map[string]string `json:"html_attributes"`
				UsePre          *bool             `json:"use_pre"`
				EscapeSequences map[string]string `json:"escape_sequences"`
				BinaryOutput    bool              `json:"binary_output"`
			}
			if err := json.Unmarshal(tc.Args, &args); err != nil {
				t.Fatalf("unmarshal args: %v", err)
			}
			val := resolveSQL(t, args.Value, args.ValueHex)

			switch tc.Fn {
			case "highlighter.html":
				var opts []sqlformatter.HTMLOption
				if len(args.HTMLAttributes) > 0 {
					opts = append(opts, sqlformatter.WithHTMLAttributes(args.HTMLAttributes))
				}
				if args.UsePre != nil {
					opts = append(opts, sqlformatter.WithUsePre(*args.UsePre))
				}
				h := sqlformatter.NewHTMLHighlighter(opts...)
				switch args.Method {
				case "highlight_token":
					got := h.HighlightToken(sqlformatter.TokenType(args.Type), val)
					assertStringOutput(t, tc.ID, got, args.BinaryOutput, tc.Out)
				case "attributes":
					var want struct {
						Output *string `json:"output"`
					}
					if err := json.Unmarshal(tc.Out, &want); err != nil {
						t.Fatalf("unmarshal out: %v", err)
					}
					got, ok := h.Attributes(sqlformatter.TokenType(args.Type))
					if want.Output == nil {
						if ok {
							t.Fatalf("Attributes = (%q, true), want nil", got)
						}
					} else if !ok || got != *want.Output {
						t.Fatalf("Attributes = (%q, %v), want (%q, true)", got, ok, *want.Output)
					}
				case "highlight_error":
					assertStringOutput(t, tc.ID, h.HighlightError(val), false, tc.Out)
				case "highlight_error_message":
					assertStringOutput(t, tc.ID, h.HighlightErrorMessage(val), false, tc.Out)
				case "output":
					assertStringOutput(t, tc.ID, h.Output(val), false, tc.Out)
				default:
					t.Fatalf("unknown html method %q", args.Method)
				}

			case "highlighter.cli":
				var opts []sqlformatter.CLIOption
				if len(args.EscapeSequences) > 0 {
					opts = append(opts, sqlformatter.WithEscapeSequences(args.EscapeSequences))
				}
				h := sqlformatter.NewCLIHighlighter(opts...)
				switch args.Method {
				case "highlight_token":
					assertStringOutput(t, tc.ID, h.HighlightToken(sqlformatter.TokenType(args.Type), val), false, tc.Out)
				case "highlight_error":
					assertStringOutput(t, tc.ID, h.HighlightError(val), false, tc.Out)
				case "highlight_error_message":
					assertStringOutput(t, tc.ID, h.HighlightErrorMessage(val), false, tc.Out)
				case "output":
					assertStringOutput(t, tc.ID, h.Output(val), false, tc.Out)
				default:
					t.Fatalf("unknown cli method %q", args.Method)
				}

			case "highlighter.null":
				h := sqlformatter.NewNullHighlighter()
				switch args.Method {
				case "highlight_token":
					assertStringOutput(t, tc.ID, h.HighlightToken(sqlformatter.TokenType(args.Type), val), false, tc.Out)
				case "highlight_error":
					assertStringOutput(t, tc.ID, h.HighlightError(val), false, tc.Out)
				case "highlight_error_message":
					assertStringOutput(t, tc.ID, h.HighlightErrorMessage(val), false, tc.Out)
				case "output":
					assertStringOutput(t, tc.ID, h.Output(val), false, tc.Out)
				default:
					t.Fatalf("unknown null method %q", args.Method)
				}

			default:
				t.Fatalf("unexpected fn %q", tc.Fn)
			}
		})
	}
}
