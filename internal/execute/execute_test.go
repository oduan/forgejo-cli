package execute

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/oduan/forgejo-cli/internal/config"
	"github.com/oduan/forgejo-cli/internal/httpclient"
	"github.com/oduan/forgejo-cli/internal/registry"
)

type fakeStore struct {
	cfg config.Config
	err error
}

func (s fakeStore) Load() (config.Config, error) {
	return s.cfg, s.err
}

func testRegistry(t *testing.T, ops []registry.Operation) registry.Registry {
	t.Helper()
	reg, err := registry.New(ops, nil)
	if err != nil {
		t.Fatalf("registry.New() error = %v", err)
	}
	return reg
}

func TestRunnerExecutesOperationWithToken(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/api/v1/user" {
			t.Errorf("path = %s, want /api/v1/user", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "token secret-token" {
			t.Errorf("Authorization = %q, want %q", got, "token secret-token")
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"login":"alice"}`)
	}))
	defer server.Close()

	var stdout bytes.Buffer
	runner := Runner{
		Registry: testRegistry(t, []registry.Operation{{
			Resource: "user",
			Action:   "current",
			Method:   http.MethodGet,
			Path:     "/user",
		}}),
		APIBasePath: "/api/v1",
		Store: fakeStore{cfg: config.Config{
			BaseURL:     server.URL,
			AccessToken: "secret-token",
		}},
		HTTPClient: httpclient.Client{Doer: server.Client()},
		Stdout:     &stdout,
	}

	if err := runner.Run(context.Background(), "user", "current", nil); err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	want := "{\n  \"login\": \"alice\"\n}\n"
	if stdout.String() != want {
		t.Fatalf("stdout = %q, want %q", stdout.String(), want)
	}
}

func TestRunnerFiltersResponseFields(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `[{"title":"First","number":1,"body":"ignore"},{"title":"Second","number":2,"body":"ignore"}]`)
	}))
	defer server.Close()

	var stdout bytes.Buffer
	runner := Runner{
		Registry: testRegistry(t, []registry.Operation{{
			Resource:   "issue",
			Action:     "list",
			Method:     http.MethodGet,
			Path:       "/repos/{owner}/{repo}/issues",
			PathParams: []string{"owner", "repo"},
		}}),
		APIBasePath: "/api/v1",
		Store: fakeStore{cfg: config.Config{
			BaseURL:     server.URL,
			AccessToken: "secret-token",
		}},
		HTTPClient: httpclient.Client{Doer: server.Client()},
		Stdout:     &stdout,
	}

	if err := runner.Run(context.Background(), "issue", "list", []string{"owner", "repo", "--fields", "title"}); err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	want := "[\n  {\n    \"title\": \"First\"\n  },\n  {\n    \"title\": \"Second\"\n  }\n]\n"
	if stdout.String() != want {
		t.Fatalf("stdout = %q, want %q", stdout.String(), want)
	}
}

func TestRunnerRequiresBaseURL(t *testing.T) {
	runner := Runner{
		Registry: testRegistry(t, []registry.Operation{{Resource: "user", Action: "current", Method: http.MethodGet, Path: "/user"}}),
		Store:    fakeStore{cfg: config.Config{AccessToken: "secret-token"}},
	}

	err := runner.Run(context.Background(), "user", "current", nil)
	if err == nil {
		t.Fatal("Run() error = nil, want error")
	}
	if !strings.Contains(err.Error(), "forgejo config set-url") {
		t.Fatalf("error = %q, want mention forgejo config set-url", err.Error())
	}
}

func TestRunnerRequiresAccessToken(t *testing.T) {
	runner := Runner{
		Registry: testRegistry(t, []registry.Operation{{Resource: "user", Action: "current", Method: http.MethodGet, Path: "/user"}}),
		Store:    fakeStore{cfg: config.Config{BaseURL: "https://forgejo.example"}},
	}

	err := runner.Run(context.Background(), "user", "current", nil)
	if err == nil {
		t.Fatal("Run() error = nil, want error")
	}
	if !strings.Contains(err.Error(), "forgejo config set-token") {
		t.Fatalf("error = %q, want mention forgejo config set-token", err.Error())
	}
}

func TestRunnerReturnsNonZeroHTTPStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `{"message":"not found"}`)
	}))
	defer server.Close()

	var stdout bytes.Buffer
	runner := Runner{
		Registry:    testRegistry(t, []registry.Operation{{Resource: "user", Action: "current", Method: http.MethodGet, Path: "/user"}}),
		APIBasePath: "/api/v1",
		Store: fakeStore{cfg: config.Config{
			BaseURL:     server.URL,
			AccessToken: "secret-token",
		}},
		HTTPClient: httpclient.Client{Doer: server.Client()},
		Stdout:     &stdout,
	}

	err := runner.Run(context.Background(), "user", "current", nil)
	if err == nil {
		t.Fatal("Run() error = nil, want error")
	}
	if !strings.Contains(err.Error(), "HTTP 404") || !strings.Contains(err.Error(), `{"message":"not found"}`) {
		t.Fatalf("error = %q, want HTTP 404 and body", err.Error())
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout = %q, want empty", stdout.String())
	}
}

func TestRunnerUnknownCommand(t *testing.T) {
	runner := Runner{Registry: testRegistry(t, nil)}

	err := runner.Run(context.Background(), "repo", "get", nil)
	if err == nil {
		t.Fatal("Run() error = nil, want error")
	}
	if !strings.Contains(err.Error(), "unknown command: forgejo repo get") {
		t.Fatalf("error = %q, want unknown command", err.Error())
	}
}

func TestRunnerRequiresConfiguredStore(t *testing.T) {
	runner := Runner{
		Registry: testRegistry(t, []registry.Operation{{Resource: "user", Action: "current", Method: http.MethodGet, Path: "/user"}}),
	}

	defer func() {
		if recovered := recover(); recovered != nil {
			t.Fatalf("Run() panicked with %v, want clear config store error", recovered)
		}
	}()
	err := runner.Run(context.Background(), "user", "current", nil)
	if err == nil {
		t.Fatal("Run() error = nil, want error")
	}
	if !strings.Contains(err.Error(), "config store is not configured") {
		t.Fatalf("error = %q, want config store is not configured", err.Error())
	}
}

func TestRunnerZeroRegistryReturnsUnknownCommand(t *testing.T) {
	runner := Runner{}

	err := runner.Run(context.Background(), "repo", "get", nil)
	if err == nil {
		t.Fatal("Run() error = nil, want error")
	}
	if !strings.Contains(err.Error(), "unknown command: forgejo repo get") {
		t.Fatalf("error = %q, want unknown command", err.Error())
	}
}

func TestRunnerZeroHTTPClientUsesDefaultClient(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/user" {
			t.Errorf("path = %s, want /api/v1/user", r.URL.Path)
		}
		fmt.Fprint(w, `{"login":"alice"}`)
	}))
	defer server.Close()

	var stdout bytes.Buffer
	runner := Runner{
		Registry:    testRegistry(t, []registry.Operation{{Resource: "user", Action: "current", Method: http.MethodGet, Path: "/user"}}),
		APIBasePath: "/api/v1",
		Store: fakeStore{cfg: config.Config{
			BaseURL:     server.URL,
			AccessToken: "secret-token",
		}},
		Stdout: &stdout,
	}

	if err := runner.Run(context.Background(), "user", "current", nil); err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if stdout.String() != "{\n  \"login\": \"alice\"\n}\n" {
		t.Fatalf("stdout = %q, want formatted JSON", stdout.String())
	}
}

func TestRunnerNilStdinWithoutBodyWorks(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"login":"alice"}`)
	}))
	defer server.Close()

	runner := Runner{
		Registry:    testRegistry(t, []registry.Operation{{Resource: "user", Action: "current", Method: http.MethodGet, Path: "/user"}}),
		APIBasePath: "/api/v1",
		Store: fakeStore{cfg: config.Config{
			BaseURL:     server.URL,
			AccessToken: "secret-token",
		}},
		HTTPClient: httpclient.Client{Doer: server.Client()},
	}

	if err := runner.Run(context.Background(), "user", "current", nil); err != nil {
		t.Fatalf("Run() error = %v", err)
	}
}

func TestRunnerNilStdinWithBodyDashReturnsParseError(t *testing.T) {
	runner := Runner{
		Registry: testRegistry(t, []registry.Operation{{Resource: "issue", Action: "create", Method: http.MethodPost, Path: "/repos/{owner}/{repo}/issues", PathParams: []string{"owner", "repo"}, HasBody: true}}),
	}

	err := runner.Run(context.Background(), "issue", "create", []string{"owner", "repo", "--body", "-"})
	if err == nil {
		t.Fatal("Run() error = nil, want error")
	}
	if !strings.Contains(err.Error(), "stdin is required for --body -") {
		t.Fatalf("error = %q, want stdin parse error", err.Error())
	}
}
