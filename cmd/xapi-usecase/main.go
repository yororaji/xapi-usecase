package main

import (
	"context"
	"os"

	"github.com/yororaji/xapi-usecase/internal/cli"
)

func main() {
	os.Exit(cli.Run(context.Background(), os.Args[1:], os.Stdout, os.Stderr, os.Getenv))
}
