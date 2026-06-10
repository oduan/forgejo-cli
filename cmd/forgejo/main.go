package main

import (
	"context"
	"os"

	"github.com/oduan/forgejo-cli/internal/cli"
)

func main() {
	os.Exit(cli.Run(context.Background(), cli.Options{
		Args:   os.Args[1:],
		Stdin:  os.Stdin,
		Stdout: os.Stdout,
		Stderr: os.Stderr,
	}))
}
