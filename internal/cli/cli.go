package cli

import (
	"context"
	"fmt"
	"io"
)

type Options struct {
	Args   []string
	Stdin  io.Reader
	Stdout io.Writer
	Stderr io.Writer
}

func Run(ctx context.Context, opts Options) int {
	_ = ctx
	stdout := opts.Stdout
	if stdout == nil {
		stdout = io.Discard
	}
	if len(opts.Args) == 0 {
		fmt.Fprintln(stdout, "Usage: forgejo <command>")
		fmt.Fprintln(stdout, "Commands: config, notification, org, organization, package, issue, repo, repository, user")
		return 0
	}
	return 1
}
