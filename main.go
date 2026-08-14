package main

import (
	"context"
	"fmt"
	"os"

	"ihavedone.com/ihd/internal/command"
)

var version = "dev"

func main() {
	cmd := command.New(version)
	if err := cmd.Run(context.Background(), os.Args); err != nil {
		fmt.Fprintln(os.Stderr, "ihd:", err)
		os.Exit(1)
	}
}
