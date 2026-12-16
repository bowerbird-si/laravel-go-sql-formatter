# Getting started

Install `laravel-go-sql-formatter`, format and compress a SQL query with the stdlib-only core package, and register the `laravelsqlformatter` service in a Laravel for Go app.

## Prerequisites

- Go 1.27 or newer
- `go.laravel.com` v0.3.0 (only if you import `laravelsqlformatter`)

## Install

```sh
go get github.com/bowerbird-si/laravel-go-sql-formatter
```

## Format and compress without a framework

The root `sqlformatter` package has zero third-party dependencies. Pass a highlighter to `sqlformatter.New`, then call `Format`, `FormatWithIndent`, `Highlight`, or `Compress`:

```go
package main

import (
	"fmt"

	sqlformatter "github.com/bowerbird-si/laravel-go-sql-formatter"
)

func main() {
	formatter := sqlformatter.New(sqlformatter.NewNullHighlighter())
	formatted := formatter.Format("SELECT id, name FROM users WHERE active = 1 ORDER BY id DESC")
	fmt.Println(formatted)
}
```

Output:

```sql
SELECT
  id,
  name
FROM
  users
WHERE
  active = 1
ORDER BY
  id DESC
```

To strip comments and collapse whitespace into a single line:

```go
sql := "-- fetch active users\nSELECT id /* pk */ FROM users WHERE active = 1;"
fmt.Println(sqlformatter.Compress(sql))
// SELECT id FROM users WHERE active = 1;
```

## Register in Laravel for Go

Install `laravelsqlformatter.New()` in `laravel.Options.Packages` to load `SQL_FORMATTER_*` environment variables and register a shared `*laravelsqlformatter.Service`:

```go
package main

import (
	"context"
	"fmt"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"github.com/bowerbird-si/laravel-go-sql-formatter/laravelsqlformatter"
)

func main() {
	app, err := laravel.New(laravel.Options{
		Env: config.NewEnv(nil),
		Packages: []laravel.Package{
			laravelsqlformatter.New(func(cfg *laravelsqlformatter.Config) {
				cfg.Highlighter = laravelsqlformatter.HighlighterNone
			}),
		},
	})
	if err != nil {
		panic(err)
	}
	defer func() { _ = app.Close() }()

	ctx := app.Context(context.Background())
	formatted, err := laravelsqlformatter.Format(ctx, "SELECT id, name FROM accounts WHERE active = 1")
	if err != nil {
		panic(err)
	}
	fmt.Println(formatted)
}
```

## Next

- Configure HTML styles, ANSI sequences, tokenization, and Laravel environment variables in [Formatting and highlighting](formatting-and-highlighting.md).
- Copy tested integration patterns from the [Cookbook](cookbook.md).
- Moving from PHP `doctrine/sql-formatter`? Read [Migrating from PHP](migrating-from-php.md).
