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

Every `diverged` row in [`parity.toml`](../parity.toml) is listed below:

1. **Default highlighter selection (`formatter.default_highlighter`):** PHP's `new SqlFormatter()` inspects `PHP_SAPI === 'cli'` to switch between `CliHighlighter` and `HtmlHighlighter`. Go has no `PHP_SAPI` runtime switch, so callers pass `NewHTMLHighlighter()`, `NewCLIHighlighter()`, or `NewNullHighlighter()` explicitly. Passing `nil` to `sqlformatter.New(nil)` deterministically defaults to `NewHTMLHighlighter()`. In Laravel for Go, select the default with `SQL_FORMATTER_HIGHLIGHTER` (`html`, `cli`, `none`, or `plain`).
2. **Standalone CLI script (`cli.binary`):** Upstream ships a PHP script at `bin/sql-formatter`. This Go library package does not install a standalone CLI binary; format queries via the Go library API or the `laravelsqlformatter` adapter.

## Migration traps

- **Use `SQL_FORMATTER_HIGHLIGHTER=none` (not `null`) in `.env`:** `go.laravel.com/config` treats the literal string `null` in environment files as an unset variable. Use `none` or `plain` in `.env` to select `NullHighlighter`; Go code accepts both `laravelsqlformatter.HighlighterNone` and `laravelsqlformatter.HighlighterNull`.
- **HTML 4.01 named entities match PHP `htmlentities`:** Non-ASCII characters with HTML 4.01 named entities (such as `é` -> `&eacute;` and `€` -> `&euro;`) are encoded by `HTMLHighlighter`, and invalid UTF-8 bytes are dropped (`ENT_COMPAT | ENT_IGNORE`). This matches upstream byte-for-byte rather than Go's `html.EscapeString`.
- **Tabs inside SQL literals during `Format`:** Matching upstream `SqlFormatter::format()`, internal indentation uses `\t` and replaces all `\t` bytes with the configured indent string at the end of formatting, including literal tabs inside strings. Use `Highlight` if you need exact original whitespace preserved.
- **Malformed indentation input:** Unbalanced `)` or `END` clauses never panic in Go; negative indentation depths are clamped safely while preserving upstream error markers (`HighlightError` and `WARNING: unclosed parentheses or section`).
