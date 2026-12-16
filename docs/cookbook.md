# Cookbook

End-to-end recipes for rendering highlighted SQL in Laravel for Go routes, normalizing SQL for logs, printing ANSI output in CLIs, and inspecting bind variables.

Every recipe below is compiled and verified in [`laravelsqlformatter/cookbook_test.go`](../laravelsqlformatter/cookbook_test.go).

## Render a highlighted SQL debug route in Laravel for Go

**Goal:** Format and syntax-highlight SQL queries inside an internal debug endpoint using CSS classes instead of inline styles while escaping HTML characters in literals.

**Setup:** Register `laravelsqlformatter.New` in `laravel.Options.Packages` with `HighlighterHTML` and custom `HTMLAttributes`.

```go
package main

import (
	"net/http"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	sqlformatter "github.com/bowerbird-si/laravel-go-sql-formatter"
	"github.com/bowerbird-si/laravel-go-sql-formatter/laravelsqlformatter"
)

func buildApp() (*laravel.App, error) {
	return laravel.New(laravel.Options{
		Env: config.NewEnv(nil),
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
}

var _ = http.StatusOK
```

**How it works and pitfalls:** `HTMLHighlighter` escapes `<script>` to `&lt;script&gt;` inside the quote `<span>`, while wrapping the result in `<pre class="sql-preview">`. Treat `HTMLAttributes` values as trusted configuration; never build them from request parameters. Protect any SQL debug endpoint with authentication and environment guards.

## Strip comments and normalize SQL for structured logs

**Goal:** Collapse multi-line SQL queries and strip `--`, `#`, and `/* ... */` comments so each query fits cleanly on one log line without altering string literals.

**Setup:** Import only the root `sqlformatter` package.

```go
raw := "-- slow query from worker\nSELECT id, /* internal */ total\nFROM invoices\nWHERE status = 'paid'  ORDER   BY  id DESC;"
normalized := sqlformatter.Compress(raw)
// Output:
// SELECT id, total FROM invoices WHERE status = 'paid' ORDER BY id DESC;
```

**How it works and pitfalls:** `Compress` preserves whitespace and comment-like sequences inside single-quoted, double-quoted, backtick-quoted, and bracket-quoted strings, and preserves PostgreSQL `#>` / `#>>` / `<#>` operators. Multi-word reserved keywords such as `ORDER   BY` collapse to a single space.

## Format SQL with ANSI colors for CLI tools

**Goal:** Print indented, syntax-highlighted SQL to a terminal from a command-line diagnostic tool.

**Setup:** Construct `sqlformatter.New(sqlformatter.NewCLIHighlighter())`.

```go
formatter := sqlformatter.New(sqlformatter.NewCLIHighlighter())
out := formatter.Format("SELECT id FROM invoices WHERE total > 100")
fmt.Print(out)
```

**How it works and pitfalls:** `CLIHighlighter.Output` appends a trailing `\n`, so use `fmt.Print` rather than `fmt.Println` to avoid an extra blank line. `CLIHighlighter` does not strip control bytes embedded in untrusted SQL; sanitize control characters before printing untrusted queries to a terminal (see [Security](security.md)).

## Extract SQL bind variables with Tokenizer and Cursor

**Goal:** Scan a SQL query for `:name` and `@name` bind variables without mistaking PostgreSQL `::type` casts or string literals for parameters.

**Setup:** Call `sqlformatter.Tokenize` and iterate with `Cursor.Next`.

```go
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
// vars == []string{":account_id", "@currency"}
```

**How it works and pitfalls:** `Tokenizer` classifies `::` as `TokenBoundary` and ignores `:name` inside quoted strings or comments, so checking `tok.IsOfType(sqlformatter.TokenVariable)` returns only variable tokens in linear O(n) time.
