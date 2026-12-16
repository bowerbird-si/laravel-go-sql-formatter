package laravelsqlformatter_test

import (
	"context"
	"fmt"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"github.com/bowerbird-si/laravel-go-sql-formatter/laravelsqlformatter"
)

func Example() {
	app, err := laravel.New(laravel.Options{
		Env: config.NewEnv(nil),
		Packages: []laravel.Package{
			laravelsqlformatter.New(func(cfg *laravelsqlformatter.Config) {
				cfg.Highlighter = laravelsqlformatter.HighlighterNull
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
	// Output:
	// SELECT
	//   id,
	//   name
	// FROM
	//   accounts
	// WHERE
	//   active = 1
}
