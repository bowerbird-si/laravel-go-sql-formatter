# Formatting and highlighting

Configure `Formatter`, built-in and custom `Highlighter` implementations, `Tokenizer`, and the `laravelsqlformatter` Laravel for Go service.

## Formatter operations

`sqlformatter.New(highlighter)` constructs a concurrency-safe `*sqlformatter.Formatter`. Passing `nil` selects `sqlformatter.NewHTMLHighlighter()` with default inline styles and `<pre>` wrapping.

- `Format(sql)` pretty-prints and highlights `sql` using `DefaultIndent` (`"  "`).
- `FormatWithIndent(sql, indent)` uses a custom indentation string such as `"    "` or `"\t"`.
- `Highlight(sql)` highlights tokens while preserving all original whitespace.
- `Compress(sql)` strips line (`--`, `#`) and block (`/* ... */`) comments and collapses whitespace runs to single spaces. You can also call the package-level `sqlformatter.Compress(sql)`.

`Format` indents each line by its nesting depth, capped at 128 levels (`MaxIndentDepth`), so the output stays proportional to the input even for deeply nested SQL. PHP indents by the full depth; see [Migrating from PHP](migrating-from-php.md#deliberate-differences-from-php).

## Highlighters

### HTMLHighlighter

`NewHTMLHighlighter(opts...)` renders mapped tokens inside `<span ...>...</span>` elements and wraps output in `<pre ...>...</pre>` unless `WithUsePre(false)` is set.

```go
h := sqlformatter.NewHTMLHighlighter(
	sqlformatter.WithUsePre(false),
	sqlformatter.WithHTMLAttributes(map[string]string{
		sqlformatter.HighlightReserved: `class="sql-kw"`,
		sqlformatter.HighlightQuote:    `class="sql-str"`,
	}),
)
html := sqlformatter.New(h).Highlight("SELECT 'ok'")
```

Every token value is escaped identically to PHP's `htmlentities($value, ENT_COMPAT | ENT_IGNORE, 'UTF-8')`: `&`, `"`, `<`, `>`, and all 248 non-ASCII HTML 4.01 named entities are encoded, single quotes remain literal, and invalid UTF-8 bytes are dropped. Attribute strings passed via `WithHTMLAttributes` or `WithHTMLAttribute` are trusted configuration embedded verbatim into tags. See [Security](security.md).

### CLIHighlighter

`NewCLIHighlighter(opts...)` wraps tokens in ANSI SGR escape sequences followed by `\x1b[0m` and appends a trailing newline in `Output`. Override individual categories with `WithEscapeSequences` or `WithEscapeSequence`:

```go
h := sqlformatter.NewCLIHighlighter(
	sqlformatter.WithEscapeSequence(sqlformatter.HighlightReserved, "\x1b[33m"),
)
ansi := sqlformatter.New(h).Format("SELECT 1")
```

### NullHighlighter and custom highlighters

`NewNullHighlighter()` returns unstyled plain text, useful for log files and tests. To render another output format, implement the `sqlformatter.Highlighter` interface (`HighlightToken`, `HighlightError`, `HighlightErrorMessage`, `Output`). Use `sqlformatter.TokenTypeToHighlight(tokenType)` to map token types to the standard category keys (`HighlightReserved`, `HighlightQuote`, `HighlightBacktickQuote`, `HighlightNumber`, `HighlightVariable`, `HighlightComment`, `HighlightBoundary`, `HighlightWord`).

## Tokenizer and Cursor

`sqlformatter.Tokenize(sql)` (or `NewTokenizer().Tokenize(sql)`) returns a `*sqlformatter.Cursor` over all lexical `Token` values in linear O(n) time:

- `Cursor.Next(except...)` and `Cursor.Previous(except...)` step through tokens while optionally skipping types such as `TokenWhitespace`.
- `Cursor.SubCursor()` clones the cursor position without copying the token slice so you can peek ahead or behind independently.
- `Token` exposes `Type()`, `Value()`, `IsOfType(types...)`, `HasExtraWhitespace()`, and `WithValue(value)`.

## Laravel for Go configuration

Register `laravelsqlformatter.New()` (or the zero value `&laravelsqlformatter.Package{}`) in `laravel.Options.Packages`. `Register` reads `SQL_FORMATTER_*` variables fail-closed from `app.Env()`, applies any Go callbacks in order, validates the resulting `Config`, and installs a shared `*laravelsqlformatter.Service`.

| Environment variable | `Config` field | Default | Allowed values |
| --- | --- | --- | --- |
| `SQL_FORMATTER_HIGHLIGHTER` | `Highlighter` | `"plain"` | `html`, `cli`, `none`, `plain` |
| `SQL_FORMATTER_INDENT_SPACES` | `Indent` | `2` (`"  "`) | Legacy fallback, integer `0` to `32` |
| `SQL_FORMATTER_INDENT` | `Indent` | `"  "` | Literal indent string (quote whitespace, e.g. `"    "`). Overrides `SQL_FORMATTER_INDENT_SPACES`. |
| `SQL_FORMATTER_HTML_USE_PRE` | `HTMLUsePre` | `true` | `true`/`false`, `1`/`0`, `yes`/`no`, `on`/`off` |
| `SQL_FORMATTER_MAX_LOGGED_SQL_BYTES` | `MaxLoggedSQLBytes` | `65536` | Non-negative integer. Zero disables truncation. |

Invalid environment variables or unknown `Config.Highlighter` values fail application startup with an error wrapping `laravelsqlformatter.ErrConfiguration` (for `Config.Validate` / `NewService`) or the offending `SQL_FORMATTER_*` key name (for `app.Env().Err()`).

For CSS class maps or custom ANSI sequences, configure `Config.HTMLAttributes` or `Config.CLIEscapeSequences` in a Go callback passed to `laravelsqlformatter.New(...)`.

Use `laravelsqlformatter.From(ctx).FormatLoggedQuery(sql, nil)` for a log entry. Pass a pointer to a duration in milliseconds to add a timing header. The service limits the input to 64 KiB by default, keeps whole UTF-8 characters and adds `/* truncated */` before formatting. The rendered text can be longer. Ordinary `Format` calls use the full input.

The adapter returns plain text by default. Choose HTML explicitly before inserting formatted SQL into an HTML page. Go strings can contain arbitrary bytes. The Rust adapter requires valid UTF-8 for formatting and compression.
