package registry

import "testing"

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
