package main

import (
	"context"
	"fmt"
	"os"

	"ihavedone.com/ihd/internal/command"
)

//nolint:gochecknoglobals // required by `-ldflags -X main.VERSION=...` at build time
var VERSION = "dev"

func main() {
	cmd := command.New(VERSION)
	if err := cmd.Run(context.Background(), os.Args); err != nil {
		fmt.Fprintln(os.Stderr, "ihd:", err)
		os.Exit(1)
	}
}
