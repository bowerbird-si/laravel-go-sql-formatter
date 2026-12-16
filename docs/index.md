# laravel-go-sql-formatter

Go port of [`doctrine/sql-formatter`](https://github.com/doctrine/sql-formatter) 1.5.4: SQL tokenizer, pretty-printer, HTML and CLI/ANSI highlighters, and query compressor.

Use the standard-library-only root `sqlformatter` package directly in any Go project, or install `laravelsqlformatter` to register a concurrency-safe service configured from `SQL_FORMATTER_*` environment variables in a Laravel for Go application.

## Start

| If you want to… | Read |
| --- | --- |
| Install the module, format your first query, and register `laravelsqlformatter.New()` | [Getting started](getting-started.md) |

## Guides

| If you want to… | Read |
| --- | --- |
| Configure formatting, HTML/CLI/Null highlighters, tokenization, and Laravel settings | [Formatting and highlighting](formatting-and-highlighting.md) |
| Copy tested recipes for Laravel debug routes, log normalization, CLI output, and bind-variable inspection | [Cookbook](cookbook.md) |

## Migration, troubleshooting, and security

| If you want to… | Read |
| --- | --- |
| Map PHP `doctrine/sql-formatter` 1.5.4 calls to Go and review deliberate differences | [Migrating from PHP](migrating-from-php.md) |
| Fix environment configuration pitfalls, unbalanced parenthesis warnings, and formatting quirks | [Troubleshooting](troubleshooting.md) |
| Review HTML escaping guarantees, trusted attribute boundaries, and linear-time tokenization | [Security](security.md) |

Community package, not affiliated with Laravel.
