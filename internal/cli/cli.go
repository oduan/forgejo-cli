package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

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
	if len(opts.Args) == 0 || opts.Args[0] == "--help" || opts.Args[0] == "-h" {
		printRootUsage(stdout)
		return 0
	}
	if opts.Args[0] == "config" {
		opts.Stdout = stdout
		opts.Stderr = stderr
		return runConfig(opts.Args[1:], opts)
	}
	if len(opts.Args) < 2 {
		return runResourceHelp(opts.Args[0], stderr)
	}

	reg, err := registry.Generated()
	if err != nil {
		fmt.Fprintf(stderr, "registry: %v\n", err)
		return 1
	}

	op, ok := reg.Lookup(opts.Args[0], opts.Args[1])
	if !ok {
		fmt.Fprintf(stderr, "unknown command: forgejo %s %s\n", opts.Args[0], opts.Args[1])
		printResourceUsage(reg, opts.Args[0], stderr)
		return 1
	}
	if hasArg(opts.Args[2:], "--fields-help") {
		printFieldsHelp(op, opts.Args[0], opts.Args[1], stdout)
		return 0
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

func printRootUsage(stdout io.Writer) {
	fmt.Fprintln(stdout, "Usage: forgejo <command>")
	fmt.Fprintf(stdout, "Commands: %s\n", strings.Join(commandNames(), ", "))
}

func commandNames() []string {
	reg, err := registry.Generated()
	if err != nil {
		return []string{"config"}
	}

	seen := map[string]bool{"config": true}
	for _, op := range reg.Operations() {
		seen[op.Resource] = true
	}
	for alias, canonical := range registry.GeneratedAliases {
		seen[alias] = true
		seen[canonical] = true
	}

	commands := make([]string, 0, len(seen))
	for command := range seen {
		commands = append(commands, command)
	}
	sort.Strings(commands)
	return commands
}

func runResourceHelp(resource string, stderr io.Writer) int {
	reg, err := registry.Generated()
	if err != nil {
		fmt.Fprintf(stderr, "registry: %v\n", err)
		return 1
	}

	if !printResourceUsage(reg, resource, stderr) {
		fmt.Fprintf(stderr, "unknown command: forgejo %s\n", resource)
	}
	return 1
}

func printResourceUsage(reg registry.Registry, resource string, stderr io.Writer) bool {
	actions := reg.Actions(resource)
	if len(actions) == 0 {
		return false
	}

	fmt.Fprintf(stderr, "Usage: forgejo %s <action>\n", resource)
	fmt.Fprintf(stderr, "Actions: %s\n", strings.Join(actionNames(actions), ", "))
	return true
}

func printFieldsHelp(op registry.Operation, resource, action string, stdout io.Writer) {
	fmt.Fprintf(stdout, "Operation: %s %s\n", resource, action)
	fmt.Fprintf(stdout, "Method: %s\n", op.Method)
	fmt.Fprintf(stdout, "Path: %s\n", op.Path)
	fmt.Fprintf(stdout, "Path params: %s\n", listOrNone(op.PathParams))
	fmt.Fprintf(stdout, "Query params: %s\n", listOrNone(op.QueryParams))
	if len(op.ResponseFields) == 0 {
		fmt.Fprintln(stdout, "Response fields: unavailable")
	} else {
		fmt.Fprintf(stdout, "Response fields: %s\n", strings.Join(op.ResponseFields, ", "))
	}
	fmt.Fprintln(stdout, "Minimal examples:")
	if containsString(op.ResponseFields, "title") {
		fmt.Fprintln(stdout, "  titles only: --fields title")
	}
	if containsString(op.ResponseFields, "number") && containsString(op.ResponseFields, "title") && containsString(op.ResponseFields, "state") {
		fmt.Fprintln(stdout, "  triage list: --fields number,title,state,updated_at")
	}
	fmt.Fprintln(stdout, "  choose only fields needed for the current task")
}

func listOrNone(values []string) string {
	if len(values) == 0 {
		return "none"
	}
	return strings.Join(values, ", ")
}

func hasArg(args []string, value string) bool {
	for _, arg := range args {
		if arg == value {
			return true
		}
	}
	return false
}

func containsString(values []string, value string) bool {
	for _, item := range values {
		if item == value {
			return true
		}
	}
	return false
}

func actionNames(actions []registry.Operation) []string {
	seen := make(map[string]bool, len(actions))
	for _, action := range actions {
		seen[action.Action] = true
	}

	names := make([]string, 0, len(seen))
	for name := range seen {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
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
		printConfigUsage(stderr)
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
		cfg, err := loadExistingOrEmpty(store)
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
		cfg, err := loadExistingOrEmpty(store)
		if err != nil {
			fmt.Fprintf(stderr, "load config: %v\n", err)
			return 1
		}
		fmt.Fprintln(stdout, cfg.AccessToken)
		return 0
	case "token-status":
		cfg, err := loadExistingOrEmpty(store)
		if err != nil {
			fmt.Fprintf(stderr, "load config: %v\n", err)
			return 1
		}
		if cfg.AccessToken == "" {
			fmt.Fprintln(stdout, "missing")
			return 0
		}
		fmt.Fprintln(stdout, "configured")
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
		printConfigUsage(stderr)
		return 1
	}
}

func printConfigUsage(stderr io.Writer) {
	fmt.Fprintln(stderr, "Usage: forgejo config <command>")
	fmt.Fprintln(stderr, "Commands: path, set-url, get-url, set-token, get-token, token-status, unset-token")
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
