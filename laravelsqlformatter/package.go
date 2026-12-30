package laravelsqlformatter

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"unicode/utf8"

	laravel "go.laravel.com"

	sqlformatter "github.com/bowerbird-si/laravel-go-sql-formatter"
)

// Service is a concurrency-safe Laravel for Go service wrapping a configured
// [*sqlformatter.Formatter] and default indentation string. Construct it with
// [NewService], [Config.Service], or by registering [Package].
type Service struct {
	config      Config
	highlighter sqlformatter.Highlighter
	formatter   *sqlformatter.Formatter
}

// NewService validates cfg and creates a concurrency-safe [Service] holding an
// independent copy of cfg.
func NewService(cfg Config) (*Service, error) {
	cloned := cfg.Clone()
	if cloned.Highlighter == "" {
		cloned.Highlighter = HighlighterNone
	}
	highlighter, err := cloned.BuildHighlighter()
	if err != nil {
		return nil, err
	}
	return &Service{
		config:      cloned,
		highlighter: highlighter,
		formatter:   sqlformatter.New(highlighter),
	}, nil
}

// Config returns an independent copy of the service's settings, or the zero
// [Config] on a nil receiver.
func (s *Service) Config() Config {
	if s == nil {
		return Config{}
	}
	return s.config.Clone()
}

// Highlighter returns the configured [sqlformatter.Highlighter], or nil on a
// nil receiver.
func (s *Service) Highlighter() sqlformatter.Highlighter {
	if s == nil {
		return nil
	}
	return s.highlighter
}

// Formatter returns the underlying [*sqlformatter.Formatter], or nil on a nil
// receiver.
func (s *Service) Formatter() *sqlformatter.Formatter {
	if s == nil {
		return nil
	}
	return s.formatter
}

// Format formats and highlights sql using the service's configured highlighter
// and default indentation. A nil receiver returns an empty string.
func (s *Service) Format(sql string) string {
	if s == nil {
		return ""
	}
	return s.formatter.FormatWithIndent(sql, s.config.Indent)
}

// FormatWithIndent formats and highlights sql using indent instead of the
// configured default indentation. A nil receiver returns an empty string.
func (s *Service) FormatWithIndent(sql, indent string) string {
	if s == nil {
		return ""
	}
	return s.formatter.FormatWithIndent(sql, indent)
}

// Highlight syntax-highlights sql while preserving original whitespace.
// A nil receiver returns an empty string.
func (s *Service) Highlight(sql string) string {
	if s == nil {
		return ""
	}
	return s.formatter.Highlight(sql)
}

// Compress strips comments and collapses whitespace in sql. A nil receiver returns an empty string.
func (s *Service) Compress(sql string) string {
	if s == nil {
		return ""
	}
	return s.formatter.Compress(sql)
}

// Tokenize breaks sql into a lexical [*sqlformatter.Cursor]. A nil receiver returns nil.
func (s *Service) Tokenize(sql string) *sqlformatter.Cursor {
	if s == nil {
		return nil
	}
	return sqlformatter.Tokenize(sql)
}

// FormatLoggedQuery formats a query for logging. When the input exceeds
// MaxLoggedSQLBytes it appends a truncation marker to the retained prefix.
// A finite duration in milliseconds adds a header. Pass nil to omit it.
func (s *Service) FormatLoggedQuery(sql string, durationMS *float64) string {
	if s == nil {
		return ""
	}
	if limit := s.config.MaxLoggedSQLBytes; limit > 0 && uint(len(sql)) > limit {
		cut := int(limit)
		// Keep complete UTF-8 characters without dropping unrelated raw bytes.
		for i := cut - 1; i >= 0 && cut-i < utf8.UTFMax; i-- {
			if utf8.RuneStart(sql[i]) {
				_, size := utf8.DecodeRuneInString(sql[i:])
				if i+size > cut {
					cut = i
				}
				break
			}
		}
		sql = sql[:cut] + " /* truncated */"
	}
	out := s.Format(sql)
	if durationMS != nil && !math.IsNaN(*durationMS) && !math.IsInf(*durationMS, 0) {
		return fmt.Sprintf("-- %.2f ms\n%s", *durationMS, out)
	}
	return out
}

// Package installs a shared [*Service] into a Laravel for Go application.
// The zero value uses [DefaultConfig] with SQL_FORMATTER_* environment
// overrides.
type Package struct {
	configure []func(cfg *Config)
}

var _ laravel.Package = (*Package)(nil)

// New returns a package to install in laravel.Options.Packages. Each non-nil
// callback runs in order after SQL_FORMATTER_* environment variables have been
// read.
func New(configure ...func(cfg *Config)) *Package {
	return &Package{configure: slices.Clone(configure)}
}

// Register installs a validated [*Service] in app. Invalid environment or
// callback settings stop application startup.
func (p *Package) Register(app *laravel.Registrar) error {
	if p == nil {
		return errors.New("laravelsqlformatter: package is nil")
	}
	if app == nil {
		return errors.New("laravelsqlformatter: registrar is nil")
	}

	cfg := DefaultConfig()
	env := app.Env()
	if env == nil {
		return errors.New("laravelsqlformatter: registrar environment is nil")
	}
	cfg.readFrom(env)
	if err := env.Err(); err != nil {
		return fmt.Errorf("laravelsqlformatter: %w", err)
	}
	for _, change := range p.configure {
		if change != nil {
			change(&cfg)
		}
	}

	svc, err := cfg.Service()
	if err != nil {
		return fmt.Errorf("laravelsqlformatter: %w", err)
	}
	app.Services(svc)
	return nil
}

// From returns the application's registered [*Service]. Like
// [laravel.ServicesOf], it panics if ctx has no application scope or the
// service is not registered.
func From(ctx context.Context) *Service {
	return laravel.ServicesOf[*Service](ctx)
}

// ConfigFrom returns an independent copy of the application's SQL formatter
// settings.
func ConfigFrom(ctx context.Context) Config {
	return From(ctx).Config()
}

// Format formats and highlights sql using the application's registered
// [*Service].
func Format(ctx context.Context, sql string) string {
	return From(ctx).Format(sql)
}

// FormatWithIndent formats and highlights sql with an explicit indentation
// string using the application's registered [*Service].
func FormatWithIndent(ctx context.Context, sql, indent string) string {
	return From(ctx).FormatWithIndent(sql, indent)
}

// Highlight highlights sql while preserving whitespace using the application's
// registered [*Service].
func Highlight(ctx context.Context, sql string) string {
	return From(ctx).Highlight(sql)
}

// Compress strips comments and collapses whitespace using the application's
// registered [*Service].
func Compress(ctx context.Context, sql string) string {
	return From(ctx).Compress(sql)
}

// Tokenize breaks sql into tokens using the application's registered
// [*Service].
func Tokenize(ctx context.Context, sql string) *sqlformatter.Cursor {
	return From(ctx).Tokenize(sql)
}
