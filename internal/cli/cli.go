package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/oduan/forgejo-cli/internal/config"
	"github.com/oduan/forgejo-cli/internal/execute"
	"github.com/oduan/forgejo-cli/internal/httpclient"
	"github.com/oduan/forgejo-cli/internal/registry"
)

type Options struct {
	Args     []string
	Stdin    io.Reader
	Stdout   io.Writer
	Stderr   io.Writer
	Env      func(string) string
	HTTPDoer httpclient.Doer
}

func Run(ctx context.Context, opts Options) int {
	stdout := opts.Stdout
	if stdout == nil {
		stdout = io.Discard
	}
	stderr := opts.Stderr
	if stderr == nil {
		stderr = io.Discard
	}
	if len(opts.Args) == 0 {
		fmt.Fprintln(stdout, "Usage: forgejo <command>")
		fmt.Fprintln(stdout, "Commands: config, notification, org, organization, package, issue, repo, repository, user")
		return 0
	}
	if opts.Args[0] == "config" {
		opts.Stdout = stdout
		opts.Stderr = stderr
		return runConfig(opts.Args[1:], opts)
	}
	if len(opts.Args) < 2 {
		fmt.Fprintf(stderr, "missing action for resource: %s\n", opts.Args[0])
		return 1
	}

	getenv := opts.Env
	if getenv == nil {
		getenv = os.Getenv
	}
	path, err := config.Path(getenv)
	if err != nil {
		fmt.Fprintf(stderr, "config path: %v\n", err)
		return 1
	}
	reg, err := registry.Generated()
	if err != nil {
		fmt.Fprintf(stderr, "registry: %v\n", err)
		return 1
	}

	runner := execute.Runner{
		Registry:    reg,
		APIBasePath: registry.GeneratedAPIBasePath,
		Store:       config.FileStore{Path: path},
		HTTPClient:  httpclient.Client{Doer: opts.HTTPDoer},
		Stdout:      stdout,
		Stdin:       opts.Stdin,
	}
	if err := runner.Run(ctx, opts.Args[0], opts.Args[1], opts.Args[2:]); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}

func runConfig(args []string, opts Options) int {
	stdout := opts.Stdout
	if stdout == nil {
		stdout = io.Discard
	}
	stderr := opts.Stderr
	if stderr == nil {
		stderr = io.Discard
	}
	getenv := opts.Env
	if getenv == nil {
		getenv = os.Getenv
	}

	path, err := config.Path(getenv)
	if err != nil {
		fmt.Fprintf(stderr, "config path: %v\n", err)
		return 1
	}
	store := config.FileStore{Path: path}

	if len(args) == 0 {
		fmt.Fprintln(stderr, "missing config command")
		return 1
	}

	switch args[0] {
	case "path":
		fmt.Fprintln(stdout, path)
		return 0
	case "set-url":
		if len(args) < 2 {
			fmt.Fprintln(stderr, "missing URL")
			return 1
		}
		cfg, err := loadExistingOrEmpty(store)
		if err != nil {
			fmt.Fprintf(stderr, "load config: %v\n", err)
			return 1
		}
		cfg.BaseURL = args[1]
		if err := store.Save(cfg); err != nil {
			fmt.Fprintf(stderr, "save config: %v\n", err)
			return 1
		}
		fmt.Fprintln(stdout, "URL saved")
		return 0
	case "get-url":
		cfg, err := store.Load()
		if err != nil {
			fmt.Fprintf(stderr, "load config: %v\n", err)
			return 1
		}
		fmt.Fprintln(stdout, cfg.BaseURL)
		return 0
	case "set-token":
		if len(args) < 2 {
			fmt.Fprintln(stderr, "missing token")
			return 1
		}
		cfg, err := loadExistingOrEmpty(store)
		if err != nil {
			fmt.Fprintf(stderr, "load config: %v\n", err)
			return 1
		}
		cfg.AccessToken = args[1]
		if err := store.Save(cfg); err != nil {
			fmt.Fprintf(stderr, "save config: %v\n", err)
			return 1
		}
		fmt.Fprintln(stdout, "Token saved")
		return 0
	case "get-token":
		cfg, err := store.Load()
		if err != nil {
			fmt.Fprintf(stderr, "load config: %v\n", err)
			return 1
		}
		fmt.Fprintln(stdout, cfg.AccessToken)
		return 0
	case "unset-token":
		cfg, err := loadExistingOrEmpty(store)
		if err != nil {
			fmt.Fprintf(stderr, "load config: %v\n", err)
			return 1
		}
		cfg.AccessToken = ""
		if err := store.Save(cfg); err != nil {
			fmt.Fprintf(stderr, "save config: %v\n", err)
			return 1
		}
		fmt.Fprintln(stdout, "Token removed")
		return 0
	default:
		fmt.Fprintf(stderr, "unknown config command: %s\n", args[0])
		return 1
	}
}

func loadExistingOrEmpty(store config.FileStore) (config.Config, error) {
	cfg, err := store.Load()
	if err == nil {
		return cfg, nil
	}
	if errors.Is(err, os.ErrNotExist) {
		return config.Config{}, nil
	}
	return config.Config{}, err
}
