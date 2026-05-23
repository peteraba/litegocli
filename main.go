// Package main is the entrypoint for the `litegocli` SQLite REPL.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/peter/litegocli/internal/app"
)

func main() {
	if err := app.New().Run(context.Background(), os.Args); err != nil {
		fmt.Fprintln(os.Stderr, "litegocli:", err)
		os.Exit(1)
	}
}
