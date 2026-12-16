package laravelsqlformatter_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	sqlformatter "github.com/bowerbird-si/laravel-go-sql-formatter"
	"github.com/bowerbird-si/laravel-go-sql-formatter/laravelsqlformatter"
)

func startApp(t *testing.T, options laravel.Options) *laravel.App {
	t.Helper()
	if options.Env == nil {
		options.Env = config.NewEnv(nil)
	}
	app, err := laravel.New(options)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := app.Close(); err != nil {
			t.Error(err)
		}
	})
	return app
}

func TestDefaultRegistration(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name string
		pkg  *laravelsqlformatter.Package
	}{
		{"constructor", laravelsqlformatter.New()},
		{"zero value", &laravelsqlformatter.Package{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			app := startApp(t, laravel.Options{
				Packages: []laravel.Package{tc.pkg},
				Routes: laravel.Routes{
					API: func(route *routing.Router, _ *config.Config) {
						route.Get("/sql", func(r *web.Request) *web.Response {
							out, err := laravelsqlformatter.Format(r.Context(), "SELECT 1")
							if err != nil {
								return web.Fail(err)
							}
							return web.Text(out)
						})
					},
				},
			})

			ctx := app.Context(t.Context())
			wantCfg := laravelsqlformatter.DefaultConfig()
			if got := laravelsqlformatter.ConfigFrom(ctx); !reflect.DeepEqual(got, wantCfg) {
				t.Fatalf("config = %+v, want %+v", got, wantCfg)
			}
			if first, second := laravelsqlformatter.From(ctx), laravelsqlformatter.From(app.Context(t.Context())); first == nil || first != second {
				t.Fatal("expected a shared Service per application")
			}

			rec := httptest.NewRecorder()
			app.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "http://localhost/api/sql", nil))
			wantBody := "<pre style=\"color: black; background-color: white;\"><span style=\"font-weight:bold;\">SELECT</span>\n  <span style=\"color: green;\">1</span></pre>"
			if rec.Code != http.StatusOK || rec.Body.String() != wantBody {
				t.Fatalf("GET /api/sql = (%d, %q), want (200, %q)", rec.Code, rec.Body.String(), wantBody)
			}

			hl, err := laravelsqlformatter.Highlight(ctx, "SELECT 1")
			if err != nil || !strings.Contains(hl, "<pre") {
				t.Fatalf("Highlight = (%q, %v)", hl, err)
			}

			cmp, err := laravelsqlformatter.Compress(ctx, "-- comment\nSELECT  1")
			if err != nil || cmp != "SELECT 1" {
				t.Fatalf("Compress = (%q, %v)", cmp, err)
			}

			cur, err := laravelsqlformatter.Tokenize(ctx, "SELECT 1")
			if err != nil {
				t.Fatal(err)
			}
			tok, ok := cur.Next()
			if !ok || tok.Value() != "SELECT" {
				t.Fatalf("Tokenize first = (%#v, %v)", tok, ok)
			}
		})
	}
}

func TestEnvironmentOverrides(t *testing.T) {
	t.Parallel()

	app := startApp(t, laravel.Options{
		Packages: []laravel.Package{laravelsqlformatter.New()},
		Env: config.NewEnv(map[string]string{
			"SQL_FORMATTER_HIGHLIGHTER":   "none",
			"SQL_FORMATTER_INDENT_SPACES": "4",
			"SQL_FORMATTER_HTML_USE_PRE":  "false",
		}),
	})

	ctx := app.Context(t.Context())
	cfg := laravelsqlformatter.ConfigFrom(ctx)
	if cfg.Highlighter != laravelsqlformatter.HighlighterNone || cfg.Indent != "    " || cfg.HTMLUsePre {
		t.Fatalf("unexpected config: %+v", cfg)
	}

	out, err := laravelsqlformatter.Format(ctx, "SELECT a FROM t")
	if err != nil {
		t.Fatal(err)
	}
	want := "SELECT\n    a\nFROM\n    t"
	if out != want {
		t.Fatalf("Format = %q, want %q", out, want)
	}

	custom, err := laravelsqlformatter.FormatWithIndent(ctx, "SELECT a FROM t", "\t")
	if err != nil {
		t.Fatal(err)
	}
	if wantTab := "SELECT\n\ta\nFROM\n\tt"; custom != wantTab {
		t.Fatalf("FormatWithIndent = %q, want %q", custom, wantTab)
	}

	// Quoted whitespace in SQL_FORMATTER_INDENT overrides SQL_FORMATTER_INDENT_SPACES.
	quotedApp := startApp(t, laravel.Options{
		Packages: []laravel.Package{laravelsqlformatter.New()},
		Env: config.NewEnv(map[string]string{
			"SQL_FORMATTER_HIGHLIGHTER": "plain",
			"SQL_FORMATTER_INDENT":      `"\t"`,
		}),
	})
	quotedCfg := laravelsqlformatter.ConfigFrom(quotedApp.Context(t.Context()))
	if quotedCfg.Highlighter != laravelsqlformatter.HighlighterNone || quotedCfg.Indent != `\t` {
		t.Fatalf("unexpected quoted config: %+v", quotedCfg)
	}
}

func TestCLIAndCustomAttributesOverrides(t *testing.T) {
	t.Parallel()

	cliApp := startApp(t, laravel.Options{
		Packages: []laravel.Package{laravelsqlformatter.New(func(cfg *laravelsqlformatter.Config) {
			cfg.Highlighter = laravelsqlformatter.HighlighterCLI
			cfg.CLIEscapeSequences = map[string]string{
				sqlformatter.HighlightReserved: "\x1b[33m",
			}
		})},
	})
	out, err := laravelsqlformatter.Highlight(cliApp.Context(t.Context()), "SELECT 1")
	if err != nil || !strings.HasPrefix(out, "\x1b[33mSELECT\x1b[0m") {
		t.Fatalf("CLI Highlight = (%q, %v)", out, err)
	}

	htmlApp := startApp(t, laravel.Options{
		Packages: []laravel.Package{laravelsqlformatter.New(func(cfg *laravelsqlformatter.Config) {
			cfg.HTMLUsePre = false
			cfg.HTMLAttributes = map[string]string{
				sqlformatter.HighlightReserved: `class="kw"`,
			}
		})},
	})
	htmlOut, err := laravelsqlformatter.Highlight(htmlApp.Context(t.Context()), "SELECT 1")
	if err != nil || htmlOut != `<span class="kw">SELECT</span> <span style="color: green;">1</span>` {
		t.Fatalf("HTML Highlight = (%q, %v)", htmlOut, err)
	}
}

func TestMalformedEnvironmentFailsStartup(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct{ key, value string }{
		{"SQL_FORMATTER_HIGHLIGHTER", "ansi"},
		{"SQL_FORMATTER_INDENT_SPACES", "-1"},
		{"SQL_FORMATTER_INDENT_SPACES", "33"},
		{"SQL_FORMATTER_INDENT_SPACES", "four"},
		{"SQL_FORMATTER_HTML_USE_PRE", "maybe"},
	} {
		t.Run(tc.key+"/"+tc.value, func(t *testing.T) {
			t.Parallel()
			app, err := laravel.New(laravel.Options{
				Packages: []laravel.Package{laravelsqlformatter.New()},
				Env:      config.NewEnv(map[string]string{tc.key: tc.value}),
			})
			if app != nil || err == nil || !strings.Contains(err.Error(), tc.key) {
				t.Fatalf("startup = (%v, %v), want error mentioning %s", app, err, tc.key)
			}
		})
	}
}

func TestInvalidConfigFailsStartup(t *testing.T) {
	t.Parallel()

	app, err := laravel.New(laravel.Options{
		Packages: []laravel.Package{laravelsqlformatter.New(func(cfg *laravelsqlformatter.Config) {
			cfg.Highlighter = "bogus"
		})},
		Env: config.NewEnv(nil),
	})
	if app != nil || !errors.Is(err, laravelsqlformatter.ErrConfiguration) {
		t.Fatalf("startup = (%v, %v), want ErrConfiguration", app, err)
	}
	if err := (laravelsqlformatter.Config{Highlighter: "bogus"}).Validate(); !errors.Is(err, laravelsqlformatter.ErrConfiguration) {
		t.Fatalf("Validate = %v, want ErrConfiguration", err)
	}
}

func TestNilReceiversAndIsolation(t *testing.T) {
	t.Parallel()

	var pkg *laravelsqlformatter.Package
	if err := pkg.Register(nil); err == nil {
		t.Fatal("expected error for nil package")
	}
	if err := laravelsqlformatter.New().Register(nil); err == nil {
		t.Fatal("expected error for nil registrar")
	}
	if err := laravelsqlformatter.New().Register(&laravel.Registrar{}); err == nil {
		t.Fatal("expected error for nil registrar env")
	}

	var svc *laravelsqlformatter.Service
	if got := svc.Config(); !reflect.DeepEqual(got, laravelsqlformatter.Config{}) {
		t.Fatalf("nil service Config = %+v", got)
	}
	if svc.Highlighter() != nil || svc.Formatter() != nil {
		t.Fatal("nil service accessors should return nil")
	}
	if _, err := svc.Format("SELECT 1"); err == nil {
		t.Fatal("expected error from nil service Format")
	}
	if _, err := svc.FormatWithIndent("SELECT 1", "  "); err == nil {
		t.Fatal("expected error from nil service FormatWithIndent")
	}
	if _, err := svc.Highlight("SELECT 1"); err == nil {
		t.Fatal("expected error from nil service Highlight")
	}
	if _, err := svc.Compress("SELECT 1"); err == nil {
		t.Fatal("expected error from nil service Compress")
	}
	if _, err := svc.Tokenize("SELECT 1"); err == nil {
		t.Fatal("expected error from nil service Tokenize")
	}

	attrs := map[string]string{sqlformatter.HighlightReserved: `class="kw"`}
	cfg := laravelsqlformatter.DefaultConfig()
	cfg.HTMLAttributes = attrs
	s, err := cfg.Service()
	if err != nil {
		t.Fatal(err)
	}
	attrs[sqlformatter.HighlightReserved] = `class="mutated"`
	if got := s.Config().HTMLAttributes[sqlformatter.HighlightReserved]; got != `class="kw"` {
		t.Fatalf("mutating original map mutated service config: %q", got)
	}
	if s.Highlighter() == nil || s.Formatter() == nil {
		t.Fatal("expected non-nil Highlighter and Formatter")
	}
}
