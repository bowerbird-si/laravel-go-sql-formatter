# Troubleshooting

Diagnose and fix common issues with Laravel environment configuration, HTML wrapping, unbalanced SQL warnings, and whitespace handling.

## `SQL_FORMATTER_HIGHLIGHTER=null` falls back to HTML

**Symptom:** Setting `SQL_FORMATTER_HIGHLIGHTER=null` in `.env` still produces `<pre>` HTML output instead of plain formatted SQL.

**Cause:** `go.laravel.com/config` treats `""`, `null`, `(null)`, `empty`, and `(empty)` as unset environment variables, so `Config.Highlighter` stays at its default (`html`).

**Fix:** Set `SQL_FORMATTER_HIGHLIGHTER=none` (or `plain`) in `.env`. In Go code callbacks, both `laravelsqlformatter.HighlighterNone` and `laravelsqlformatter.HighlighterNull` work.

## `SQL_FORMATTER_INDENT` with spaces is ignored

**Symptom:** Setting `SQL_FORMATTER_INDENT=    ` (unquoted spaces) in `.env` keeps the default two-space indentation.

**Cause:** `go.laravel.com/config` trims surrounding unquoted whitespace from environment values before reading them, turning unquoted spaces into an empty (unset) value.

**Fix:** Use `SQL_FORMATTER_INDENT_SPACES=4` for space indentation, or wrap whitespace in quotes such as `SQL_FORMATTER_INDENT="    "`.

## Application startup fails with `laravelsqlformatter: invalid configuration`

**Symptom:** `laravel.New(...)` or `laravelsqlformatter.NewService(cfg)` returns an error matching `errors.Is(err, laravelsqlformatter.ErrConfiguration)` or mentioning a `SQL_FORMATTER_*` key.

**Cause:** `Register` validates environment variables and `Config` fail-closed at startup. An unsupported `SQL_FORMATTER_HIGHLIGHTER` (anything other than `html`, `cli`, `none`, `plain`), out-of-range `SQL_FORMATTER_INDENT_SPACES` (outside `0..32`), or non-boolean `SQL_FORMATTER_HTML_USE_PRE` stops boot.

**Fix:** Check the error message for the exact key name and set a valid value. In tests, verify `errors.Is(err, laravelsqlformatter.ErrConfiguration)` for invalid `Config` structs.

## Formatted SQL ends with `WARNING: unclosed parentheses or section`

**Symptom:** `Format` appends `WARNING: unclosed parentheses or section` (highlighted as an error in HTML/CLI mode) or highlights a stray `)` in red.

**Cause:** The input SQL has more opening `(` / `CASE` / `BEGIN` / `LOOP` blocks than matching `)` / `END` closers, or an extra closing `)`.

**Fix:** Check the input SQL for unbalanced delimiters. This warning matches upstream `doctrine/sql-formatter` 1.5.4; if you only want syntax highlighting without structural indentation, call `Highlight(sql)` instead.

## HTML output includes an unwanted `<pre>` wrapper

**Symptom:** Embedding `Format` or `Highlight` output inside an existing `<pre><code>` block produces nested `<pre>` tags.

**Cause:** `HTMLHighlighter` wraps output in `<pre style="...">...</pre>` by default (`WithUsePre(true)` / `SQL_FORMATTER_HTML_USE_PRE=true`).

**Fix:** Pass `sqlformatter.WithUsePre(false)` to `NewHTMLHighlighter`, or set `SQL_FORMATTER_HTML_USE_PRE=false` (or `cfg.HTMLUsePre = false`) in `laravelsqlformatter`.

## Literal tab characters inside SQL strings expand to spaces in `Format`

**Symptom:** `Format("SELECT 'a\tb'")` turns the `\t` inside `'a\tb'` into two spaces (`"  "`).

**Cause:** Matching upstream `doctrine/sql-formatter` 1.5.4, `Format` uses `\t` internally for indentation and replaces all `\t` bytes with `indent` at the end.

**Fix:** Call `FormatWithIndent(sql, "\t")` if you need literal tabs preserved, or use `Highlight(sql)` / `Compress(sql)` when you do not need structural re-indentation.
