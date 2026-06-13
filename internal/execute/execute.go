package execute

import (
	"context"
	"fmt"
	"io"

	"github.com/oduan/forgejo-cli/internal/config"
	"github.com/oduan/forgejo-cli/internal/httpclient"
	"github.com/oduan/forgejo-cli/internal/output"
	"github.com/oduan/forgejo-cli/internal/registry"
)

// ConfigStore loads Forgejo CLI configuration for command execution.
type ConfigStore interface {
	Load() (config.Config, error)
}

// Runner executes registry-backed Forgejo API operations.
type Runner struct {
	Registry    registry.Registry
	APIBasePath string
	Store       ConfigStore
	HTTPClient  httpclient.Client
	Stdout      io.Writer
	Stdin       io.Reader
}

// Run resolves, parses, authenticates, executes, and formats one Forgejo API operation.
func (r Runner) Run(ctx context.Context, resource, action string, args []string) error {
	op, ok := r.Registry.Lookup(resource, action)
	if !ok {
		return fmt.Errorf("unknown command: forgejo %s %s", resource, action)
	}

	inv, err := ParseInvocation(args, r.Stdin)
	if err != nil {
		return err
	}

	if r.Store == nil {
		return fmt.Errorf("config store is not configured")
	}
	cfg, err := r.Store.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	if cfg.BaseURL == "" {
		return fmt.Errorf("base URL is required; run forgejo config set-url <forgejo-base-url>")
	}
	if cfg.AccessToken == "" {
		return fmt.Errorf("access token is required; run forgejo config set-token <access-token>")
	}

	requestURL, err := BuildURL(cfg.BaseURL, r.APIBasePath, op, inv.PathArgs, inv.Query)
	if err != nil {
		return err
	}

	resp, err := r.HTTPClient.Do(ctx, httpclient.Request{
		Method:      op.Method,
		URL:         requestURL,
		AccessToken: cfg.AccessToken,
		Body:        inv.Body,
		BodySet:     inv.BodySet,
	})
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(resp.Body))
	}

	stdout := r.Stdout
	if stdout == nil {
		stdout = io.Discard
	}
	if len(inv.Fields) > 0 {
		return output.WriteBodyWithFields(stdout, resp.Body, inv.Fields)
	}
	return output.WriteBody(stdout, resp.Body)
}
