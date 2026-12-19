# Threat model: laravel-go-sql-formatter

This document defines the security boundaries, threats, and mitigations for
`github.com/bowerbird-si/laravel-go-sql-formatter` (core package `sqlformatter`
and Laravel for Go adapter `laravelsqlformatter`).

## Assets and trust boundaries

- **Untrusted input:** Arbitrary SQL strings supplied by users, logs, query
  debuggers, or external APIs and passed to `Tokenize`, `Formatter.Format`,
  `Formatter.Highlight`, or `Compress`.
- **Trusted configuration:** HTML attribute strings passed to
  `WithHTMLAttributes` / `WithHTMLAttribute` and ANSI escape sequences passed to
  `WithEscapeSequences` / `WithEscapeSequence`. Matching upstream
  `doctrine/sql-formatter`, attribute strings are embedded verbatim into HTML
  tags and must never be populated from untrusted user input.
- **Out of scope:** SQL injection prevention, SQL authorization, and SQL
  execution. This package is a lexical formatter, syntax highlighter, and
  comment stripper; it never connects to a database or executes SQL.

## Threat analysis and mitigations

| Threat | Attack vector | Mitigation in this package |
| --- | --- | --- |
| **Cross-site scripting (XSS) in highlighted SQL** | SQL literals, identifiers, comments, or keywords containing `<script>`, `"`, `&`, or `>` rendered via `HTMLHighlighter` | `HTMLHighlighter.HighlightToken` escapes `&`, `"`, `<`, `>`, and all 248 non-ASCII HTML 4.01 named entities identically to PHP's `htmlentities($value, ENT_COMPAT \| ENT_IGNORE, 'UTF-8')`. Single quotes are left unescaped (`ENT_COMPAT`), which is safe inside `<span>` element text content. |
| **Invalid UTF-8 smuggling in HTML output** | Raw binary or malformed UTF-8 byte sequences inside SQL strings | `HTMLHighlighter.HighlightToken` strips invalid UTF-8 bytes identically to PHP `ENT_IGNORE` so HTML output is always valid UTF-8, verified by `TestHighlightBinaryInvalidUTF8` and `FuzzHighlightHTML`. |
| **HTML attribute injection via misconfiguration** | Untrusted input passed to `WithHTMLAttributes` / `WithHTMLAttribute` or `HTMLHighlighter.HighlightError` | Documented as trusted configuration in Go doc comments and `docs/security.md`. `Formatter.Format` only passes `")"` to `HighlightError` and the constant warning string to `HighlightErrorMessage`. |
| **ReDoS / quadratic tokenization** | Pathological SQL containing long runs of quotes, escapes, whitespace, repeated multi-word keyword prefixes, or tens of thousands of function calls | `Tokenizer` uses a hand-written linear-time O(n) byte scanner with zero backtracking regular expressions. `Formatter.Format` bounds inline-parentheses lookahead to 250 tokens and appends to a `[]byte` buffer with O(1) trailing trims. Verified by `TestFormatLongConcatLinearTime` (40,000 calls) and fuzzing. |
| **Panics or infinite loops on malformed SQL** | Unmatched closing parentheses `)`, stray `END`/`WHEN`/`ELSE` clauses, unclosed quotes, unclosed block comments, trailing backslashes | Negative indentation depth is clamped when emitting tabs and unwinding newlines so malformed inputs never panic or loop indefinitely. Where PHP 8 throws `ValueError` (a stray token right after a newline, as in `a;)`), `Formatter.Format` returns the text formatted so far and marks the token. Verified by `TestFormatWithIndentAndMalformedInputsDoNotPanic`, `TestStrayTokenAfterStatementReturnsText` and four fuzz targets. |
| **Quadratic output growth from deep nesting** | Deeply nested parentheses, `CASE` or `BEGIN` blocks passed to `Formatter.Format` | PHP writes the full nesting depth in front of every line, so `n` nested parentheses produce about `n²/2` bytes of indentation. Indentation is capped at 128 levels (`MaxIndentDepth`), so the output stays proportional to the input. Verified by `TestIndentationIsCapped`. |
| **HTML injection through an error value** | Untrusted text passed to `HTMLHighlighter.HighlightError` or `HighlightErrorMessage`, which PHP leaves unescaped | The value is escaped with the same HTML 4.01 entities as every other token. Verified by `TestHTMLHighlighterEscapesErrorValues`. |
| **Terminal escape injection in CLI output** | Untrusted SQL containing raw ANSI CSI/OSC control sequences rendered with `CLIHighlighter` | Matching upstream `doctrine/sql-formatter`, `CLIHighlighter` wraps tokens in ANSI SGR sequences without stripping control characters embedded in the input SQL. Applications printing untrusted SQL to a terminal should strip or sanitize C0/C1 control characters beforehand (documented in `docs/security.md`). |
| **Unintended network or filesystem access** | Compromised or leaky dependencies | Root `sqlformatter` package imports only the Go standard library (`slices`, `strings`, `unicode/utf8`) with zero network, filesystem, or exec imports, enforced by `stdlib_test.go`. |

## Verification

- `stdlib_test.go` enforces that the root `sqlformatter` package imports only
  the Go standard library.
- `sqlformatter_test.go` verifies HTML XSS/entity escaping (error values included), binary invalid UTF-8
  stripping, 40,000-element linear-time formatting, the indentation cap, and panic-free handling of
  malformed inputs.
- `fuzz_test.go` defines four fuzz targets (`FuzzTokenize`, `FuzzFormat`,
  `FuzzHighlightHTML`, `FuzzCompress`) with committed seed corpora under
  `testdata/fuzz/`.
- `conformance_test.go` verifies byte-identical output against the shared PHP
  oracle fixtures from `doctrine/sql-formatter` 1.5.4, apart from the cases
  listed in `differences.json` (the documented differences in `parity.toml`).
