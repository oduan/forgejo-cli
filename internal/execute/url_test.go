package execute

import (
	"net/url"
	"strings"
	"testing"

	"github.com/oduan/forgejo-cli/internal/registry"
)

func TestBuildURLBindsPathArgsAndQuery(t *testing.T) {
	op := registry.Operation{
		Method:     "GET",
		Path:       "/repos/{owner}/{repo}/issues",
		PathParams: []string{"owner", "repo"},
	}
	query := url.Values{}
	query.Set("state", "open")
	query.Set("labels", "bug fix")

	got, err := BuildURL("https://forgejo.invalid/", "/api/v1", op, []string{"octo", "hello world"}, query)
	if err != nil {
		t.Fatalf("BuildURL() error = %v", err)
	}

	want := "https://forgejo.invalid/api/v1/repos/octo/hello%20world/issues?labels=bug+fix&state=open"
	if got != want {
		t.Fatalf("BuildURL() = %q, want %q", got, want)
	}
}

func TestBuildURLRejectsMissingPathArg(t *testing.T) {
	op := registry.Operation{
		Path:       "/repos/{owner}/{repo}/issues",
		PathParams: []string{"owner", "repo"},
	}

	_, err := BuildURL("https://forgejo.invalid", "/api/v1", op, []string{"octo"}, nil)
	if err == nil {
		t.Fatal("BuildURL() error = nil, want error")
	}
	if !strings.Contains(err.Error(), "repo") {
		t.Fatalf("error = %q, want missing repo", err.Error())
	}
}

func TestBuildURLRejectsMissingBaseURL(t *testing.T) {
	op := registry.Operation{Path: "/repos", PathParams: nil}

	_, err := BuildURL("", "/api/v1", op, nil, nil)
	if err == nil {
		t.Fatal("BuildURL() error = nil, want error")
	}
}

func TestBuildURLRejectsInvalidBaseURL(t *testing.T) {
	op := registry.Operation{Path: "/repos", PathParams: nil}

	_, err := BuildURL("https://", "/api/v1", op, nil, nil)
	if err == nil {
		t.Fatal("BuildURL() error = nil, want error")
	}
}

func TestBuildURLRejectsExtraPathArgs(t *testing.T) {
	op := registry.Operation{
		Path:       "/repos/{owner}",
		PathParams: []string{"owner"},
	}

	_, err := BuildURL("https://forgejo.invalid", "/api/v1", op, []string{"octo", "extra"}, nil)
	if err == nil {
		t.Fatal("BuildURL() error = nil, want error")
	}
	if !strings.Contains(err.Error(), "extra path arg") {
		t.Fatalf("error = %q, want extra path arg", err.Error())
	}
}
