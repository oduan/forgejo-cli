package registry

import (
	"reflect"
	"testing"
)

func TestRegistryLookupUsesAliases(t *testing.T) {
	r, err := New([]Operation{
		{Resource: "repository", Action: "get", Method: "GET", Path: "/repos/{owner}/{repo}", OperationID: "repoGet"},
	}, map[string]string{"repo": "repository"})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	got, ok := r.Lookup("repo", "get")
	if !ok {
		t.Fatalf("Lookup() ok = false, want true")
	}
	if got.OperationID != "repoGet" {
		t.Fatalf("Lookup() OperationID = %q, want %q", got.OperationID, "repoGet")
	}
}

func TestRegistryRejectsDuplicateResourceAction(t *testing.T) {
	_, err := New([]Operation{
		{Resource: "issue", Action: "list", Method: "GET", Path: "/repos/{owner}/{repo}/issues", OperationID: "issueList"},
		{Resource: "issue", Action: "list", Method: "GET", Path: "/issues", OperationID: "issueListAll"},
	}, nil)
	if err == nil {
		t.Fatalf("New() error = nil, want duplicate error")
	}
}

func TestRegistryCopiesOperationMetadata(t *testing.T) {
	ops := []Operation{
		{
			Resource:    "repository",
			Action:      "get",
			Method:      "GET",
			Path:        "/repos/{owner}/{repo}",
			OperationID: "repoGet",
			PathParams:  []string{"owner", "repo"},
			QueryParams: []string{"ref"},
		},
	}
	r, err := New(ops, nil)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	ops[0].PathParams[0] = "mutated-owner"
	ops[0].QueryParams[0] = "mutated-ref"

	fromLookup, ok := r.Lookup("repository", "get")
	if !ok {
		t.Fatalf("Lookup() ok = false, want true")
	}
	assertParams(t, "Lookup()", fromLookup, []string{"owner", "repo"}, []string{"ref"})

	fromOperations := r.Operations()
	if len(fromOperations) != 1 {
		t.Fatalf("Operations() length = %d, want 1", len(fromOperations))
	}
	assertParams(t, "Operations()[0]", fromOperations[0], []string{"owner", "repo"}, []string{"ref"})

	fromOperations[0].PathParams[0] = "returned-path-mutated"
	fromOperations[0].QueryParams[0] = "returned-query-mutated"
	fromActions := r.Actions("repository")
	if len(fromActions) != 1 {
		t.Fatalf("Actions() length = %d, want 1", len(fromActions))
	}
	assertParams(t, "Actions()[0]", fromActions[0], []string{"owner", "repo"}, []string{"ref"})
}

func TestRegistryRejectsAliasToAlias(t *testing.T) {
	_, err := New(nil, map[string]string{"r": "repo", "repo": "repository"})
	if err == nil {
		t.Fatalf("New() error = nil, want alias-to-alias error")
	}
}

func TestActionsForResourceAreSorted(t *testing.T) {
	r, err := New([]Operation{
		{Resource: "user", Action: "starred", Method: "GET", Path: "/user/starred", OperationID: "userStarred"},
		{Resource: "user", Action: "current", Method: "GET", Path: "/user", OperationID: "userCurrent"},
	}, nil)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	got := r.Actions("user")
	if len(got) != 2 {
		t.Fatalf("Actions() length = %d, want 2", len(got))
	}
	if got[0].Action != "current" || got[1].Action != "starred" {
		t.Fatalf("Actions() order = [%q, %q], want [current, starred]", got[0].Action, got[1].Action)
	}
}

func assertParams(t *testing.T, name string, op Operation, wantPathParams, wantQueryParams []string) {
	t.Helper()
	if !reflect.DeepEqual(op.PathParams, wantPathParams) {
		t.Fatalf("%s PathParams = %#v, want %#v", name, op.PathParams, wantPathParams)
	}
	if !reflect.DeepEqual(op.QueryParams, wantQueryParams) {
		t.Fatalf("%s QueryParams = %#v, want %#v", name, op.QueryParams, wantQueryParams)
	}
}
