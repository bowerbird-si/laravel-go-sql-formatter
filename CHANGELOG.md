# Changelog

All notable changes to this package. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow the package standards'
versioning rules: while the version is `0.x`, a minor release may break, a patch never does.

## [Unreleased]

### Deprecated

- `Version` retains its current value. Read the module version from `runtime/debug.ReadBuildInfo` instead.

## [0.3.0] - 2026-12-30

### Changed

- **Breaking:** The Laravel adapter defaults to plain text. Set `SQL_FORMATTER_HIGHLIGHTER=html` for HTML. Use `SQL_FORMATTER_INDENT` for literal indentation. The adapter reads `SQL_FORMATTER_INDENT_SPACES` only when the literal setting is absent.
- **Breaking:** Service methods and context helpers return a single result. A nil service returns an empty string or a nil cursor.

### Added

- `Service.FormatLoggedQuery` limits input to 64 KiB by default. Set `SQL_FORMATTER_MAX_LOGGED_SQL_BYTES=0` to disable truncation. Ordinary formatting has no input cap.

### Fixed

- `sqlformatter.Version` now matches the module release.

### Migration from 0.2

To keep HTML output, set `SQL_FORMATTER_HIGHLIGHTER=html`. Check for a nil service before calling it if you need to distinguish a missing service from empty output.

Before:

    html, err := service.Format(sql)
    if err != nil { return err }

After:

    html := service.Format(sql)

## [0.2.0] - 2026-12-28

Requires `go.laravel.com` v0.7.0 (was v0.4.0).

### Changed

- **Breaking:** requires `go.laravel.com` v0.7.0 (was v0.4.0).

### Migration from 0.1

Before, your application's `go.mod` listed:

```go
require (
    github.com/bowerbird-si/laravel-go-sql-formatter v0.1.0
    go.laravel.com v0.4.0
)
```

Update both dependencies:

```sh
go get go.laravel.com@v0.7.0 github.com/bowerbird-si/laravel-go-sql-formatter@v0.2.0
go mod tidy
```

After, your `go.mod` should list:

```go
require (
    github.com/bowerbird-si/laravel-go-sql-formatter v0.2.0
    go.laravel.com v0.7.0
)
```

No package API changes are needed.

## [0.1.0] - 2026-12-19

Requires `go.laravel.com` v0.4.0 for the `laravelsqlformatter` package.

### Added

- `github.com/bowerbird-si/laravel-go-sql-formatter`, a port of `doctrine/sql-formatter` 1.5.4 that uses only the standard library: `Tokenizer`, `Cursor` and `Token`; `Formatter` with `Format`, `Highlight` and `Compress`; and the `NullHighlighter`, `HTMLHighlighter` and `CLIHighlighter` implementations of the `Highlighter` interface.
- `laravelsqlformatter`, the Laravel for Go adapter: `Config` with its `SQL_FORMATTER_*` environment variables, `Service`, and the package-level `Format`, `Highlight`, `Compress` and `Tokenize`.
- 144 PHP fixtures shared with the Rust port of the package, and five documented differences from PHP (the README's "Differences from PHP").
