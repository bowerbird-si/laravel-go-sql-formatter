# Migrating from PHP

Map `doctrine/sql-formatter` 1.5.4 PHP calls to `laravel-go-sql-formatter` in Go, review both deliberate differences, and avoid common migration traps.

## Before and after

PHP (`doctrine/sql-formatter` 1.5.4):

```php
<?php

use Doctrine\SqlFormatter\HtmlHighlighter;
use Doctrine\SqlFormatter\NullHighlighter;
use Doctrine\SqlFormatter\SqlFormatter;

$plain = (new SqlFormatter(new NullHighlighter()))->format($sql, '    ');
$html  = (new SqlFormatter(new HtmlHighlighter(['reserved' => 'class="kw"'], false)))->highlight($sql);
$short = (new SqlFormatter())->compress($sql);
```

Go (`laravel-go-sql-formatter`):

```go
plain := sqlformatter.New(sqlformatter.NewNullHighlighter()).FormatWithIndent(sql, "    ")
html := sqlformatter.New(sqlformatter.NewHTMLHighlighter(
	sqlformatter.WithHTMLAttribute(sqlformatter.HighlightReserved, `class="kw"`),
	sqlformatter.WithUsePre(false),
)).Highlight(sql)
short := sqlformatter.Compress(sql)
```

## API mapping

| PHP (`Doctrine\SqlFormatter`) | Go (`sqlformatter`) |
| --- | --- |
| `new SqlFormatter($highlighter)` | `sqlformatter.New(highlighter)` |
| `$formatter->format($sql)` | `formatter.Format(sql)` |
| `$formatter->format($sql, $indent)` | `formatter.FormatWithIndent(sql, indent)` |
| `$formatter->highlight($sql)` | `formatter.Highlight(sql)` |
| `$formatter->compress($sql)` | `formatter.Compress(sql)` or `sqlformatter.Compress(sql)` |
| `new NullHighlighter()` | `sqlformatter.NewNullHighlighter()` |
| `new HtmlHighlighter($attrs, $usePre)` | `sqlformatter.NewHTMLHighlighter(WithHTMLAttributes(attrs), WithUsePre(usePre))` |
| `$html->attributes($type)` | `html.Attributes(tokenType)` |
| `new CliHighlighter($escapeSeqs)` | `sqlformatter.NewCLIHighlighter(WithEscapeSequences(seqs))` |
| `Highlighter` interface | `sqlformatter.Highlighter` interface |
| `Highlighter::TOKEN_TYPE_TO_HIGHLIGHT` | `sqlformatter.TokenTypeToHighlight(tokenType)` |
| `(new Tokenizer())->tokenize($sql)` | `sqlformatter.Tokenize(sql)` or `sqlformatter.NewTokenizer().Tokenize(sql)` |
| `Token::TOKEN_TYPE_*` | `TokenWhitespace` .. `TokenVariable` (same integer values `0..11`) |
| `Token::value()`, `type()`, `isOfType()`, `hasExtraWhitespace()`, `withValue()` | `tok.Value()`, `Type()`, `IsOfType()`, `HasExtraWhitespace()`, `WithValue()` |
| `Cursor::next()`, `previous()`, `subCursor()` | `cur.Next()`, `Previous()`, `SubCursor()` |

## Deliberate differences from PHP

The five `diverged` rows in [`parity.toml`](../parity.toml) are listed below:

1. **Default highlighter selection (`formatter.default_highlighter`):** PHP's `new SqlFormatter()` inspects `PHP_SAPI === 'cli'` to switch between `CliHighlighter` and `HtmlHighlighter`. Go has no `PHP_SAPI` runtime switch, so callers pass `NewHTMLHighlighter()`, `NewCLIHighlighter()`, or `NewNullHighlighter()` explicitly. Passing `nil` to `sqlformatter.New(nil)` deterministically defaults to `NewHTMLHighlighter()`. In Laravel for Go, select the default with `SQL_FORMATTER_HIGHLIGHTER` (`html`, `cli`, `none`, or `plain`).
2. **Standalone CLI script (`cli.binary`):** Upstream ships a PHP script at `bin/sql-formatter`. This Go library package does not install a standalone CLI binary; format queries via the Go library API or the `laravelsqlformatter` adapter.
3. **A stray token after a statement returns text (`formatter.format_stray_token_after_statement`):** On PHP 8, `format()` throws `ValueError` when a stray token lowers the indentation below zero right after a newline, because it then repeats the indentation tab a negative number of times. `a;)`, `SELECT a; END`, `SELECT a; ELSE b` and `x; END LOOP` all throw. This port returns the text formatted so far and marks the stray token as an error, as it does for every unmatched `)`. Code that calls `format()` inside a `try`/`catch` for that `ValueError` can drop the handler. Upstream tracks the exception as [doctrine/sql-formatter#141](https://github.com/doctrine/sql-formatter/issues/141).
4. **Escaped error values (`highlighter.html_error_value`):** PHP's `HtmlHighlighter::highlightError()` and `highlightErrorMessage()` put their value into the `<span>` unescaped, so a direct call with untrusted text can inject HTML. This port escapes the value with the same HTML 4.01 entities as every other token. `Formatter.Format` only passes `)` and a constant warning to them, so its output does not change.
5. **Indentation stops at 128 levels (`formatter.format_deep_nesting`):** PHP writes the full nesting depth in front of every line, so deeply nested parentheses, `CASE` or `BEGIN` blocks make its output grow with the square of the depth. This port indents lines with at most 128 indent strings (`MaxIndentDepth`), so the output stays proportional to the input. Queries nested less than 129 levels are formatted exactly like PHP.

`testdata/conformance/fixtures/differences.json` holds this port's output for the cases where it differs from PHP on purpose.

## Migration traps

- **Use `SQL_FORMATTER_HIGHLIGHTER=none` (not `null`) in `.env`:** `go.laravel.com/config` treats the literal string `null` in environment files as an unset variable. Use `none` or `plain` in `.env` to select `NullHighlighter`; Go code accepts both `laravelsqlformatter.HighlighterNone` and `laravelsqlformatter.HighlighterNull`.
- **HTML 4.01 named entities match PHP `htmlentities`:** Non-ASCII characters with HTML 4.01 named entities (such as `é` -> `&eacute;` and `€` -> `&euro;`) are encoded by `HTMLHighlighter`, and invalid UTF-8 bytes are dropped (`ENT_COMPAT | ENT_IGNORE`). This matches upstream byte-for-byte rather than Go's `html.EscapeString`.
- **Tabs inside SQL literals during `Format`:** Matching upstream `SqlFormatter::format()`, internal indentation uses `\t` and replaces all `\t` bytes with the configured indent string at the end of formatting, including literal tabs inside strings. Use `Highlight` if you need exact original whitespace preserved.
- **Malformed indentation input:** Unbalanced `)` or `END` clauses never panic in Go; negative indentation depths are clamped safely while preserving upstream error markers (`HighlightError` and `WARNING: unclosed parentheses or section`). Where PHP 8 throws `ValueError` for a stray token right after a newline (as for `a;)` or `SELECT a; END`), this package returns the text and marks the token.
- **A closing quote at the very end of the SQL:** The upstream patterns end a quoted token with `$`, which also matches before a final newline. So in `SELECT 'a'\n` the quote token is `'a'\n`, newline included, and `Highlight` puts the newline inside the `<span>`. The same goes for backtick and bracket quotes and for `@'name'` variables. This port reproduces it.
- **A number before a quote:** The upstream lookahead for numbers lists `"'`` without the brackets of a character class, so a lone quote does not end a number: `12'x'` gives the word `12`. The fractional part is optional in the upstream pattern, so `1.5e3` gives the number `1`, a `.`, and the word `5e3`. This port reproduces both. Upstream tracks scientific notation as [doctrine/sql-formatter#186](https://github.com/doctrine/sql-formatter/issues/186).
- **A two-word keyword without its delimiter:** Upstream matches `UNION ALL` and the other two-word keywords with an atomic group, so `UNION ALLx` and `ORDER BY'x'` give the plain reserved words `UNION` and `ORDER`, which do not start a new line. `UNION SELECT` still gives the top-level `UNION`. This port reproduces it.
