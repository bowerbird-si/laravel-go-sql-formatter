package laravelsqlformatter_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	sqlformatter "github.com/bowerbird-si/laravel-go-sql-formatter"
	"github.com/bowerbird-si/laravel-go-sql-formatter/laravelsqlformatter"
)

// TestCookbookQueryInspectorRoute verifies the cookbook recipe for rendering a
// highlighted SQL debug panel in a Laravel for Go HTTP route.
func TestCookbookQueryInspectorRoute(t *testing.T) {
	t.Parallel()

	app := startApp(t, laravel.Options{
		Packages: []laravel.Package{
			laravelsqlformatter.New(func(cfg *laravelsqlformatter.Config) {
				cfg.Highlighter = laravelsqlformatter.HighlighterHTML
				cfg.HTMLUsePre = true
				cfg.HTMLAttributes = map[string]string{
					sqlformatter.HighlightReserved: `class="sql-keyword"`,
					sqlformatter.HighlightQuote:    `class="sql-string"`,
					sqlformatter.HighlightPre:      `class="sql-preview"`,
				}
			}),
		},
		Routes: laravel.Routes{
			API: func(route *routing.Router, _ *config.Config) {
				route.Get("/debug/query", func(r *web.Request) *web.Response {
					sql := "SELECT id, email FROM accounts WHERE status = 'active' AND name = '<script>'"
					html, err := laravelsqlformatter.Format(r.Context(), sql)
					if err != nil {
						return web.Fail(err)
					}
					return web.HTML(html)
				})
			},
		},
	})

	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "http://localhost/api/debug/query", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	body := rec.Body.String()
	if !strings.HasPrefix(body, `<pre class="sql-preview"><span class="sql-keyword">SELECT</span>`) {
		t.Fatalf("unexpected HTML prefix: %q", body)
	}
	if strings.Contains(body, "<script>") || !strings.Contains(body, "&lt;script&gt;") {
		t.Fatalf("expected escaped script tag in HTML output: %q", body)
	}
}

// TestCookbookLogNormalizer verifies the cookbook recipe for compressing SQL
// queries before writing structured log lines.
func TestCookbookLogNormalizer(t *testing.T) {
	t.Parallel()

	raw := "-- slow query from worker\nSELECT id, /* internal */ total\nFROM invoices\nWHERE status = 'paid'  ORDER   BY  id DESC;"
	got := sqlformatter.Compress(raw)
	want := "SELECT id, total FROM invoices WHERE status = 'paid' ORDER BY id DESC;"
	if got != want {
		t.Fatalf("Compress = %q, want %q", got, want)
	}
}

// TestCookbookCLIDiagnosticOutput verifies the cookbook recipe for ANSI terminal
// query formatting.
func TestCookbookCLIDiagnosticOutput(t *testing.T) {
	t.Parallel()

	formatter := sqlformatter.New(sqlformatter.NewCLIHighlighter())
	out := formatter.Format("SELECT id FROM invoices WHERE total > 100")
	if !strings.HasSuffix(out, "\n") || !strings.Contains(out, "\x1b[37mSELECT\x1b[0m") || !strings.Contains(out, "\x1b[32;1m100\x1b[0m") {
		t.Fatalf("unexpected CLI output: %q", out)
	}
}

// TestCookbookExtractReferencedVariables verifies the cookbook recipe for
// inspecting SQL bind variables via Tokenizer and Cursor.
func TestCookbookExtractReferencedVariables(t *testing.T) {
	t.Parallel()

	cursor := sqlformatter.Tokenize("SELECT * FROM invoices WHERE account_id = :account_id AND currency = @currency")
	var vars []string
	for {
		tok, ok := cursor.Next()
		if !ok {
			break
		}
		if tok.IsOfType(sqlformatter.TokenVariable) {
			vars = append(vars, tok.Value())
		}
	}
	if len(vars) != 2 || vars[0] != ":account_id" || vars[1] != "@currency" {
		t.Fatalf("vars = %#v, want [:account_id @currency]", vars)
	}
}
