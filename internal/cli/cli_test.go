package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/oduan/forgejo-cli/internal/config"
	"github.com/oduan/forgejo-cli/internal/registry"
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

func TestRunShowsGeneratedCommandsWithNoArgs(t *testing.T) {
	exitCode, stdout, stderr := runCLI(t, nil)

	if exitCode != 0 {
		t.Fatalf("exit code = %d, want 0", exitCode)
	}
	if !strings.Contains(stdout, "Usage: forgejo <command>") || !strings.Contains(stdout, "Commands:") {
		t.Fatalf("stdout = %q, want top-level usage and command list", stdout)
	}
	for _, command := range []string{"config", "repo", "repository", "user"} {
		if !strings.Contains(stdout, command) {
			t.Fatalf("stdout = %q, want representative command %q", stdout, command)
		}
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
}

func TestRunShowsHelpWithHelpFlags(t *testing.T) {
	for _, flag := range []string{"--help", "-h"} {
		t.Run(flag, func(t *testing.T) {
			exitCode, stdout, stderr := runCLI(t, []string{flag})

			if exitCode != 0 {
				t.Fatalf("exit code = %d, want 0", exitCode)
			}
			if !strings.Contains(stdout, "Usage: forgejo <command>") || !strings.Contains(stdout, "Commands:") {
				t.Fatalf("stdout = %q, want root usage", stdout)
			}
			if stderr != "" {
				t.Fatalf("stderr = %q, want empty", stderr)
			}
		})
	}
}

func TestConfigHelpListsSubcommands(t *testing.T) {
	exitCode, stdout, stderr := runCLI(t, []string{"config"})

	if exitCode != 1 {
		t.Fatalf("exit code = %d, want 1", exitCode)
	}
	if stdout != "" {
		t.Fatalf("stdout = %q, want empty", stdout)
	}
	for _, command := range []string{"path", "set-url", "get-url", "set-token", "get-token", "token-status", "unset-token"} {
		if !strings.Contains(stderr, command) {
			t.Fatalf("stderr = %q, want config subcommand %q", stderr, command)
		}
	}
}

func TestResourceHelpListsActions(t *testing.T) {
	exitCode, stdout, stderr := runCLI(t, []string{"repo"})

	if exitCode != 1 {
		t.Fatalf("exit code = %d, want 1", exitCode)
	}
	if stdout != "" {
		t.Fatalf("stdout = %q, want empty", stdout)
	}
	if !strings.Contains(stderr, "Usage: forgejo repo <action>") || !strings.Contains(stderr, "get") {
		t.Fatalf("stderr = %q, want repo usage with get action", stderr)
	}
}

func TestFieldsHelpForIssueListDoesNotRequireConfigOrPathArgs(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "missing.json")
	t.Setenv(config.EnvConfigPath, configPath)

	exitCode, stdout, stderr := runCLI(t, []string{"issue", "list", "--fields-help"})

	if exitCode != 0 {
		t.Fatalf("exit code = %d, want 0; stderr = %q", exitCode, stderr)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
	for _, want := range []string{
		"Operation: issue list",
		"Method: GET",
		"Path: /repos/{owner}/{repo}/issues",
		"Path params: owner, repo",
		"Query params:",
		"page",
		"limit",
		"Response fields:",
		"title",
		"--fields title",
	} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("stdout = %q, want %q", stdout, want)
		}
	}
}

func TestActionNamesAreSortedAndDeduplicated(t *testing.T) {
	ops := []registry.Operation{
		{Action: "zeta"},
		{Action: "alpha"},
		{Action: "alpha"},
		{Action: "beta"},
	}

	got := actionNames(ops)
	want := []string{"alpha", "beta", "zeta"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("actionNames() = %v, want %v", got, want)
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

func TestConfigTokenStatusReportsMissingAndConfiguredWithoutLeakingToken(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "config.json")
	t.Setenv("FORGEJO_CLI_CONFIG", configPath)
	const token = "secret-token"

	exitCode, stdout, stderr := runCLI(t, []string{"config", "token-status"})
	if exitCode != 0 {
		t.Fatalf("token-status missing exit code = %d, want 0; stderr = %q", exitCode, stderr)
	}
	if strings.TrimSpace(stdout) != "missing" {
		t.Fatalf("token-status missing stdout = %q, want missing", stdout)
	}
	if strings.Contains(stdout, token) || strings.Contains(stderr, token) {
		t.Fatalf("token-status missing output must not leak token: stdout=%q stderr=%q", stdout, stderr)
	}
	if stderr != "" {
		t.Fatalf("token-status missing stderr = %q, want empty", stderr)
	}

	exitCode, stdout, stderr = runCLI(t, []string{"config", "set-token", token})
	if exitCode != 0 {
		t.Fatalf("set-token exit code = %d, want 0; stderr = %q", exitCode, stderr)
	}

	exitCode, stdout, stderr = runCLI(t, []string{"config", "token-status"})
	if exitCode != 0 {
		t.Fatalf("token-status configured exit code = %d, want 0; stderr = %q", exitCode, stderr)
	}
	if strings.TrimSpace(stdout) != "configured" {
		t.Fatalf("token-status configured stdout = %q, want configured", stdout)
	}
	if strings.Contains(stdout, token) || strings.Contains(stderr, token) {
		t.Fatalf("token-status configured output must not leak token: stdout=%q stderr=%q", stdout, stderr)
	}
	if stderr != "" {
		t.Fatalf("token-status configured stderr = %q, want empty", stderr)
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

func TestConfigGetURLReturnsEmptyWhenConfigMissing(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "missing.json")
	t.Setenv("FORGEJO_CLI_CONFIG", configPath)

	exitCode, stdout, stderr := runCLI(t, []string{"config", "get-url"})

	if exitCode != 0 {
		t.Fatalf("exit code = %d, want 0; stderr = %q", exitCode, stderr)
	}
	if stdout != "\n" {
		t.Fatalf("stdout = %q, want empty line", stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
}

func TestConfigGetTokenReturnsEmptyWhenConfigMissing(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "missing.json")
	t.Setenv("FORGEJO_CLI_CONFIG", configPath)

	exitCode, stdout, stderr := runCLI(t, []string{"config", "get-token"})

	if exitCode != 0 {
		t.Fatalf("exit code = %d, want 0; stderr = %q", exitCode, stderr)
	}
	if stdout != "\n" {
		t.Fatalf("stdout = %q, want empty line", stdout)
	}
	if strings.Contains(stdout, "secret") || strings.Contains(stderr, "secret") {
		t.Fatalf("output must not leak token: stdout=%q stderr=%q", stdout, stderr)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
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

func TestResourceCommandDispatchesToRunner(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/user" {
			t.Errorf("path = %s, want /api/v1/user", r.URL.Path)
		}
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if got := r.Header.Get("Authorization"); got != "token secret-token" {
			t.Errorf("Authorization = %q, want token secret-token", got)
		}
		fmt.Fprint(w, `{"login":"alice"}`)
	}))
	defer server.Close()
	writeConfig(t, server.URL, "secret-token")

	exitCode, stdout, stderr := runCLI(t, []string{"user", "current"})

	if exitCode != 0 {
		t.Fatalf("exit code = %d, want 0; stderr = %q", exitCode, stderr)
	}
	if stdout != "{\n  \"login\": \"alice\"\n}\n" {
		t.Fatalf("stdout = %q, want formatted JSON", stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
}

func TestRepoAliasDispatchesRepositoryCommand(t *testing.T) {
	var gotPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		fmt.Fprint(w, `{"full_name":"owner/repo"}`)
	}))
	defer server.Close()
	writeConfig(t, server.URL, "secret-token")

	exitCode, _, stderr := runCLI(t, []string{"repo", "get", "owner", "repo"})

	if exitCode != 0 {
		t.Fatalf("exit code = %d, want 0; stderr = %q", exitCode, stderr)
	}
	if gotPath != "/api/v1/repos/owner/repo" {
		t.Fatalf("path = %s, want /api/v1/repos/owner/repo", gotPath)
	}
}

func TestIssueListMissingPathArgsPrintsMissingPathParameter(t *testing.T) {
	writeConfig(t, "https://forgejo.invalid", "secret-token")

	exitCode, stdout, stderr := runCLI(t, []string{"issue", "list"})

	if exitCode == 0 {
		t.Fatalf("exit code = %d, want non-zero", exitCode)
	}
	if stdout != "" {
		t.Fatalf("stdout = %q, want empty", stdout)
	}
	if !strings.Contains(stderr, "missing path parameter") || !strings.Contains(stderr, "owner") {
		t.Fatalf("stderr = %q, want missing owner path parameter", stderr)
	}
}

func TestIssueListSendsQueryToConfiguredServer(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/api/v1/repos/owner/repo/issues" {
			t.Errorf("path = %s, want /api/v1/repos/owner/repo/issues", r.URL.Path)
		}
		if got := r.URL.Query().Get("state"); got != "open" {
			t.Errorf("state query = %q, want open", got)
		}
		fmt.Fprint(w, `[{"title":"Hello"}]`)
	}))
	defer server.Close()
	writeConfig(t, server.URL, "secret-token")

	exitCode, stdout, stderr := runCLI(t, []string{"issue", "list", "owner", "repo", "--query", "state=open"})

	if exitCode != 0 {
		t.Fatalf("exit code = %d, want 0; stderr = %q", exitCode, stderr)
	}
	if !strings.Contains(stdout, `"title": "Hello"`) {
		t.Fatalf("stdout = %q, want formatted issue response", stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
}

func TestIssueListWithPaginationAndFieldsFiltersOutput(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/api/v1/repos/owner/repo/issues" {
			t.Errorf("path = %s, want /api/v1/repos/owner/repo/issues", r.URL.Path)
		}
		if got := r.URL.Query().Get("page"); got != "1" {
			t.Errorf("page query = %q, want 1", got)
		}
		if got := r.URL.Query().Get("limit"); got != "50" {
			t.Errorf("limit query = %q, want 50", got)
		}
		fmt.Fprint(w, `[{"title":"Only title","number":1,"body":"long body"}]`)
	}))
	defer server.Close()
	writeConfig(t, server.URL, "secret-token")

	exitCode, stdout, stderr := runCLI(t, []string{"issue", "list", "owner", "repo", "--query", "page=1", "--query", "limit=50", "--fields", "title"})

	if exitCode != 0 {
		t.Fatalf("exit code = %d, want 0; stderr = %q", exitCode, stderr)
	}
	want := "[\n  {\n    \"title\": \"Only title\"\n  }\n]\n"
	if stdout != want {
		t.Fatalf("stdout = %q, want %q", stdout, want)
	}
	if strings.Contains(stdout, "body") || strings.Contains(stdout, "number") {
		t.Fatalf("stdout = %q, should omit unrequested fields", stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
}

func TestIssueCreateSendsJSONBodyAndAuthHeader(t *testing.T) {
	const wantBody = `{"title":"Hello"}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/api/v1/repos/owner/repo/issues" {
			t.Errorf("path = %s, want /api/v1/repos/owner/repo/issues", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "token secret-token" {
			t.Errorf("Authorization = %q, want token secret-token", got)
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("read request body: %v", err)
		}
		if string(body) != wantBody {
			t.Errorf("body = %q, want %q", string(body), wantBody)
		}
		fmt.Fprint(w, `{"title":"Hello"}`)
	}))
	defer server.Close()
	writeConfig(t, server.URL, "secret-token")

	exitCode, stdout, stderr := runCLI(t, []string{"issue", "create", "owner", "repo", "--body-json", wantBody})

	if exitCode != 0 {
		t.Fatalf("exit code = %d, want 0; stderr = %q", exitCode, stderr)
	}
	if !strings.Contains(stdout, `"title": "Hello"`) {
		t.Fatalf("stdout = %q, want formatted issue response", stdout)
	}
	if stderr != "" {
		t.Fatalf("stderr = %q, want empty", stderr)
	}
}

func TestUnknownResourceCommandPrintsHelpfulError(t *testing.T) {
	writeConfig(t, "https://forgejo.invalid", "secret-token")

	exitCode, stdout, stderr := runCLI(t, []string{"repo", "missing-action"})

	if exitCode != 1 {
		t.Fatalf("exit code = %d, want 1", exitCode)
	}
	if stdout != "" {
		t.Fatalf("stdout = %q, want empty", stdout)
	}
	if !strings.Contains(stderr, "unknown command") {
		t.Fatalf("stderr = %q, want unknown command", stderr)
	}
	if !strings.Contains(stderr, "Usage: forgejo repo <action>") || !strings.Contains(stderr, "get") {
		t.Fatalf("stderr = %q, want resource usage with actions", stderr)
	}
}

func writeConfig(t *testing.T, baseURL, token string) {
	t.Helper()

	configPath := filepath.Join(t.TempDir(), "config.json")
	t.Setenv(config.EnvConfigPath, configPath)
	data, err := json.Marshal(config.Config{BaseURL: baseURL, AccessToken: token})
	if err != nil {
		t.Fatalf("marshal config: %v", err)
	}
	if err := os.WriteFile(configPath, data, 0o600); err != nil {
		t.Fatalf("write config: %v", err)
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
