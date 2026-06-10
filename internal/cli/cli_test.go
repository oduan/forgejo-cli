package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunShowsHelpWithNoArgs(t *testing.T) {
	var stdout, stderr bytes.Buffer

	exitCode := Run(context.Background(), Options{
		Args:   []string{},
		Stdout: &stdout,
		Stderr: &stderr,
	})

	if exitCode != 0 {
		t.Fatalf("exit code = %d, want 0", exitCode)
	}
	if !strings.Contains(stdout.String(), "Usage: forgejo <command>") {
		t.Fatalf("stdout = %q, want usage text", stdout.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
}

func TestConfigPathPrintsEnvOverridePath(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "config.json")
	t.Setenv("FORGEJO_CLI_CONFIG", configPath)

	exitCode, stdout, stderr := runCLI(t, []string{"config", "path"})

	if exitCode != 0 {
		t.Fatalf("exit code = %d, want 0; stderr = %q", exitCode, stderr)
	}
	if strings.TrimSpace(stdout) != configPath {
		t.Fatalf("stdout = %q, want %q", stdout, configPath)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
}

func TestConfigSetAndGetURL(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "config.json")
	t.Setenv("FORGEJO_CLI_CONFIG", configPath)

	exitCode, stdout, stderr := runCLI(t, []string{"config", "set-url", "https://forgejo.invalid"})
	if exitCode != 0 {
		t.Fatalf("set-url exit code = %d, want 0; stderr = %q", exitCode, stderr)
	}
	if strings.TrimSpace(stdout) != "URL saved" {
		t.Fatalf("set-url stdout = %q, want URL saved", stdout)
	}
	if stderr != "" {
		t.Fatalf("set-url stderr = %q, want empty", stderr)
	}

	exitCode, stdout, stderr = runCLI(t, []string{"config", "get-url"})
	if exitCode != 0 {
		t.Fatalf("get-url exit code = %d, want 0; stderr = %q", exitCode, stderr)
	}
	if strings.TrimSpace(stdout) != "https://forgejo.invalid" {
		t.Fatalf("get-url stdout = %q, want URL", stdout)
	}
	if stderr != "" {
		t.Fatalf("get-url stderr = %q, want empty", stderr)
	}
}

func TestConfigSetGetAndUnsetToken(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "config.json")
	t.Setenv("FORGEJO_CLI_CONFIG", configPath)

	exitCode, stdout, stderr := runCLI(t, []string{"config", "set-token", "secret-token"})
	if exitCode != 0 {
		t.Fatalf("set-token exit code = %d, want 0; stderr = %q", exitCode, stderr)
	}
	if strings.TrimSpace(stdout) != "Token saved" {
		t.Fatalf("set-token stdout = %q, want Token saved", stdout)
	}
	if strings.Contains(stdout, "secret-token") {
		t.Fatalf("set-token stdout = %q, must not print token", stdout)
	}
	if stderr != "" {
		t.Fatalf("set-token stderr = %q, want empty", stderr)
	}

	exitCode, stdout, stderr = runCLI(t, []string{"config", "get-token"})
	if exitCode != 0 {
		t.Fatalf("get-token exit code = %d, want 0; stderr = %q", exitCode, stderr)
	}
	if strings.TrimSpace(stdout) != "secret-token" {
		t.Fatalf("get-token stdout = %q, want token", stdout)
	}
	if stderr != "" {
		t.Fatalf("get-token stderr = %q, want empty", stderr)
	}

	exitCode, stdout, stderr = runCLI(t, []string{"config", "unset-token"})
	if exitCode != 0 {
		t.Fatalf("unset-token exit code = %d, want 0; stderr = %q", exitCode, stderr)
	}
	if strings.TrimSpace(stdout) != "Token removed" {
		t.Fatalf("unset-token stdout = %q, want Token removed", stdout)
	}
	if stderr != "" {
		t.Fatalf("unset-token stderr = %q, want empty", stderr)
	}

	exitCode, stdout, stderr = runCLI(t, []string{"config", "get-token"})
	if exitCode != 0 {
		t.Fatalf("get-token after unset exit code = %d, want 0; stderr = %q", exitCode, stderr)
	}
	if strings.TrimSpace(stdout) != "" {
		t.Fatalf("get-token after unset stdout = %q, want empty", stdout)
	}
}

func TestConfigUnsetTokenCreatesEmptyConfigWhenMissing(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "config.json")
	t.Setenv("FORGEJO_CLI_CONFIG", configPath)

	exitCode, stdout, stderr := runCLI(t, []string{"config", "unset-token"})
	if exitCode != 0 {
		t.Fatalf("unset-token exit code = %d, want 0; stderr = %q", exitCode, stderr)
	}
	if strings.TrimSpace(stdout) != "Token removed" {
		t.Fatalf("unset-token stdout = %q, want Token removed", stdout)
	}
	if stderr != "" {
		t.Fatalf("unset-token stderr = %q, want empty", stderr)
	}
	if _, err := os.Stat(configPath); err != nil {
		t.Fatalf("config file was not created: %v", err)
	}

	exitCode, stdout, stderr = runCLI(t, []string{"config", "get-token"})
	if exitCode != 0 {
		t.Fatalf("get-token exit code = %d, want 0; stderr = %q", exitCode, stderr)
	}
	if strings.TrimSpace(stdout) != "" {
		t.Fatalf("get-token stdout = %q, want empty", stdout)
	}
}

func runCLI(t *testing.T, args []string) (int, string, string) {
	t.Helper()

	var stdout, stderr bytes.Buffer
	exitCode := Run(context.Background(), Options{
		Args:   args,
		Stdout: &stdout,
		Stderr: &stderr,
		Env:    os.Getenv,
	})
	return exitCode, stdout.String(), stderr.String()
}
