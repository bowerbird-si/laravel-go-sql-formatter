package sqlformatter_test

import (
	"fmt"

	sqlformatter "github.com/bowerbird-si/laravel-go-sql-formatter"
)

// Example demonstrates formatting and compressing a SQL query without HTML
// markup. The README quick start shows this example, and CI runs it.
func Example() {
	formatter := sqlformatter.New(sqlformatter.NewNullHighlighter())
	formatted := formatter.Format("SELECT id, name FROM users WHERE active = 1 ORDER BY id DESC")
	fmt.Println(formatted)
	// Output:
	// SELECT
	//   id,
	//   name
	// FROM
	//   users
	// WHERE
	//   active = 1
	// ORDER BY
	//   id DESC
}

// ExampleFormatter_Highlight demonstrates HTML syntax highlighting while
// preserving the original whitespace.
func ExampleFormatter_Highlight() {
	formatter := sqlformatter.New(sqlformatter.NewHTMLHighlighter(sqlformatter.WithUsePre(false)))
	fmt.Println(formatter.Highlight("SELECT 1"))
	// Output:
	// <span style="font-weight:bold;">SELECT</span> <span style="color: green;">1</span>
}

// ExampleCompress demonstrates comment stripping and whitespace compression.
func ExampleCompress() {
	sql := "-- fetch active users\nSELECT id /* pk */ FROM users WHERE active = 1;"
	fmt.Println(sqlformatter.Compress(sql))
	// Output:
	// SELECT id FROM users WHERE active = 1;
}
