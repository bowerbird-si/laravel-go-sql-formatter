package laravelsqlformatter

import (
	"errors"
	"fmt"
	"maps"
	"strconv"
	"strings"

	"go.laravel.com/config"

	sqlformatter "github.com/bowerbird-si/laravel-go-sql-formatter"
)

// ErrConfiguration is returned when [Config] or SQL_FORMATTER_* environment
// variables contain an unsupported or invalid setting.
var ErrConfiguration = errors.New("laravelsqlformatter: invalid configuration")

// HighlighterKind selects which built-in [sqlformatter.Highlighter] the Laravel
// service uses.
type HighlighterKind string

const (
	// HighlighterHTML selects [*sqlformatter.HTMLHighlighter].
	HighlighterHTML HighlighterKind = "html"

	// HighlighterCLI selects [*sqlformatter.CLIHighlighter].
	HighlighterCLI HighlighterKind = "cli"

	// HighlighterNone selects [*sqlformatter.NullHighlighter]. Use "none" (or
	// "plain") in SQL_FORMATTER_HIGHLIGHTER because go.laravel.com/config treats
	// the literal word "null" as an unset environment variable.
	HighlighterNone HighlighterKind = "none"

	// HighlighterNull is an alias for [HighlighterNone] when configuring
	// [Config] directly in Go code.
	HighlighterNull HighlighterKind = "null"
)

// Config holds settings for the Laravel for Go SQL formatter [Service]. Start
// with [DefaultConfig] for the Laravel defaults.
type Config struct {
	// MaxLoggedSQLBytes caps input to Service.FormatLoggedQuery. Zero disables truncation.
	MaxLoggedSQLBytes uint

	// Highlighter selects the built-in highlighter: [HighlighterHTML] ("html"),
	// [HighlighterCLI] ("cli"), or [HighlighterNone] ("none" / "plain", default)
	// via SQL_FORMATTER_HIGHLIGHTER. In Go code, [HighlighterNull] ("null") is
	// also accepted.
	Highlighter HighlighterKind

	// Indent sets the default indentation string used by [Service.Format]
	// (default "  "). In environment configuration, set SQL_FORMATTER_INDENT_SPACES
	// to a non-negative integer (for example "4") or quote whitespace in
	// SQL_FORMATTER_INDENT (for example `"    "`), since go.laravel.com/config
	// trims unquoted whitespace before unquoting.
	Indent string

	// HTMLUsePre controls whether [HighlighterHTML] wraps output in a <pre>
	// element (SQL_FORMATTER_HTML_USE_PRE, default true).
	HTMLUsePre bool

	// HTMLAttributes merges custom HTML attribute strings over
	// [*sqlformatter.HTMLHighlighter] defaults when Highlighter is
	// [HighlighterHTML]. Attribute strings are trusted configuration inserted
	// verbatim into HTML tags.
	HTMLAttributes map[string]string

	// CLIEscapeSequences merges custom ANSI escape prefixes over
	// [*sqlformatter.CLIHighlighter] defaults when Highlighter is
	// [HighlighterCLI].
	CLIEscapeSequences map[string]string
}

// DefaultConfig selects plain text, two spaces and a 64 KiB logged query limit.
func DefaultConfig() Config {
	return Config{
		Highlighter:       HighlighterNone,
		MaxLoggedSQLBytes: 64 << 10,
		Indent:            sqlformatter.DefaultIndent,
		HTMLUsePre:        true,
	}
}

// Clone returns an independent copy of c, copying optional configuration maps.
func (c Config) Clone() Config {
	c.HTMLAttributes = maps.Clone(c.HTMLAttributes)
	c.CLIEscapeSequences = maps.Clone(c.CLIEscapeSequences)
	return c
}

// BuildHighlighter validates c and constructs the configured
// [sqlformatter.Highlighter].
func (c Config) BuildHighlighter() (sqlformatter.Highlighter, error) {
	switch c.Highlighter {
	case HighlighterHTML:
		opts := []sqlformatter.HTMLOption{
			sqlformatter.WithUsePre(c.HTMLUsePre),
		}
		if len(c.HTMLAttributes) > 0 {
			opts = append(opts, sqlformatter.WithHTMLAttributes(c.HTMLAttributes))
		}
		return sqlformatter.NewHTMLHighlighter(opts...), nil
	case HighlighterCLI:
		var opts []sqlformatter.CLIOption
		if len(c.CLIEscapeSequences) > 0 {
			opts = append(opts, sqlformatter.WithEscapeSequences(c.CLIEscapeSequences))
		}
		return sqlformatter.NewCLIHighlighter(opts...), nil
	case "", HighlighterNone, HighlighterNull, "plain":
		return sqlformatter.NewNullHighlighter(), nil
	default:
		return nil, fmt.Errorf("%w: unknown highlighter %q (expected %q, %q, or %q)",
			ErrConfiguration, c.Highlighter, HighlighterHTML, HighlighterCLI, HighlighterNone)
	}
}

// Validate checks every field in c fail-closed before constructing a [Service].
func (c Config) Validate() error {
	_, err := c.BuildHighlighter()
	return err
}

// Service validates c and returns a concurrency-safe [*Service].
func (c Config) Service() (*Service, error) {
	return NewService(c)
}

func (c *Config) readFrom(env *config.Env) {
	if env == nil {
		return
	}
	c.Highlighter = env.Value("SQL_FORMATTER_HIGHLIGHTER", c.Highlighter, parseHighlighterKind)
	if v, ok := env.Lookup("SQL_FORMATTER_INDENT"); ok {
		c.Indent = v
	} else if _, ok := env.Lookup("SQL_FORMATTER_INDENT_SPACES"); ok {
		spaces := env.Value("SQL_FORMATTER_INDENT_SPACES", -1, parseIndentSpaces)
		if spaces >= 0 {
			c.Indent = strings.Repeat(" ", spaces)
		}
	}
	c.MaxLoggedSQLBytes = env.Value("SQL_FORMATTER_MAX_LOGGED_SQL_BYTES", c.MaxLoggedSQLBytes, func(raw string) (uint, error) {
		n, err := strconv.ParseUint(raw, 10, strconv.IntSize)
		return uint(n), err
	})
	c.HTMLUsePre = env.Bool("SQL_FORMATTER_HTML_USE_PRE", c.HTMLUsePre)
}

func parseHighlighterKind(raw string) (HighlighterKind, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "html":
		return HighlighterHTML, nil
	case "cli":
		return HighlighterCLI, nil
	case "none", "plain":
		return HighlighterNone, nil
	default:
		return "", errors.New("must be 'html', 'cli', 'none', or 'plain'")
	}
}

func parseIndentSpaces(raw string) (int, error) {
	v, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || v < 0 || v > 32 {
		return 0, errors.New("must be an integer from 0 to 32")
	}
	return v, nil
}
