# Security

Trust boundaries, HTML escaping guarantees, linear-time tokenization, and application responsibilities when formatting or highlighting untrusted SQL.

For the full threat model, see [threat-model.md](../design/threat-model.md). To report a vulnerability, follow [SECURITY.md](../SECURITY.md).

## What this package enforces

- **HTML escaping in `HTMLHighlighter`:** `HTMLHighlighter.HighlightToken` encodes `&`, `"`, `<`, `>`, and all 248 non-ASCII HTML 4.01 named entities identically to PHP's `htmlentities($value, ENT_COMPAT | ENT_IGNORE, 'UTF-8')`. Single quotes are left unescaped (`ENT_COMPAT`), which is safe inside `<span>` text content.
- **Invalid UTF-8 stripping in HTML mode:** Invalid UTF-8 byte sequences in input SQL are dropped identically to PHP's `ENT_IGNORE` so highlighted HTML is always valid UTF-8.
- **Linear-time tokenization and formatting:** `Tokenizer` uses a hand-written O(n) byte scanner with zero backtracking regular expressions. `Formatter.Format` bounds inline-parenthesis lookahead to 250 tokens, uses a `[]byte` buffer with O(1) trailing trims, and caps indentation at 128 levels (`MaxIndentDepth`), so its output stays proportional to the input. PHP has no cap: deeply nested parentheses, `CASE` or `BEGIN` blocks make its output grow with the square of the depth (see "Differences from PHP" in the README).
- **Panic-free handling of malformed SQL:** Unclosed quotes, unclosed block comments, trailing backslashes, and unbalanced `)` / `END` / `WHEN` / `ELSE` tokens never panic or enter infinite loops. A stray token right after a statement, such as `)` in `a;)`, makes PHP 8 throw `ValueError` from `format()`; here `Format` returns the text formatted so far and marks the stray token as an error.
- **Escaped error values:** Unlike PHP's `HtmlHighlighter::highlightError()`, `HTMLHighlighter.HighlightError` and `HighlightErrorMessage` escape their value, so an error message that quotes SQL cannot inject HTML.
- **No I/O in the core package:** The root `sqlformatter` package imports only Go standard library packages (`slices`, `strings`, `unicode/utf8`) with no network, filesystem, or database calls.

## What your application must still do

- **Treat HTML attributes as trusted configuration:** `WithHTMLAttributes`, `WithHTMLAttribute`, and `Config.HTMLAttributes` insert attribute strings verbatim into `<span>` and `<pre>` tags, matching upstream `doctrine/sql-formatter`. Never populate attribute strings from untrusted user input.
- **Sanitize control characters before printing untrusted SQL to a terminal:** `CLIHighlighter` wraps tokens in ANSI SGR escape sequences without stripping raw escape or control bytes present in the input SQL. Strip C0/C1 control characters (other than `\t` and `\n`) before printing untrusted SQL to a terminal.
- **Do not use this package for SQL injection defense:** `sqlformatter` is a lexical formatter and highlighter, not a SQL parser, sanitizer, or query firewall. Always use parameterized queries when executing SQL.
- **Bound request payload sizes at the HTTP boundary:** Limit request body sizes before formatting user-supplied SQL in HTTP endpoints so large payloads cannot exhaust memory.

## Verification

- `fuzz_test.go` defines four Go fuzz targets (`FuzzTokenize`, `FuzzFormat`, `FuzzHighlightHTML`, `FuzzCompress`) with committed seed corpora under `testdata/fuzz/`.
- `stdlib_test.go` verifies that root `sqlformatter` production files import only the Go standard library.
- `sqlformatter_test.go` verifies HTML XSS/entity escaping (error values included), binary invalid UTF-8 stripping, 40,000-element linear-time formatting, the indentation cap, and malformed inputs.
