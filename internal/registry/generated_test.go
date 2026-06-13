package registry

import "testing"

func TestGeneratedRegistryMatchesSelectedForgejoOperations(t *testing.T) {
	if GeneratedAPIBasePath != "/api/v1" {
		t.Fatalf("GeneratedAPIBasePath = %q, want /api/v1", GeneratedAPIBasePath)
	}
	if len(GeneratedOperations) != 403 {
		t.Fatalf("len(GeneratedOperations) = %d, want 403", len(GeneratedOperations))
	}

	generated, err := Generated()
	if err != nil {
		t.Fatalf("Generated() error = %v", err)
	}

	if got := generated.CanonicalResource("repo"); got != "repository" {
		t.Fatalf("repo alias canonicalized to %q, want repository", got)
	}
	if got := generated.CanonicalResource("org"); got != "organization" {
		t.Fatalf("org alias canonicalized to %q, want organization", got)
	}

	issueList, ok := generated.Lookup("issue", "list")
	if !ok {
		t.Fatal("Lookup(\"issue\", \"list\") ok = false, want true")
	}
	for _, field := range []string{"title", "body", "number", "state"} {
		if !containsString(issueList.ResponseFields, field) {
			t.Fatalf("issue list ResponseFields = %v, want %q", issueList.ResponseFields, field)
		}
	}

	for _, tc := range []struct {
		resource string
		action   string
	}{
		{resource: "user", action: "current"},
		{resource: "repo", action: "get"},
		{resource: "issue", action: "list"},
		{resource: "issue", action: "create"},
		{resource: "notification", action: "list"},
		{resource: "org", action: "list"},
		{resource: "package", action: "get"},
	} {
		t.Run(tc.resource+"_"+tc.action, func(t *testing.T) {
			if _, ok := generated.Lookup(tc.resource, tc.action); !ok {
				t.Fatalf("Lookup(%q, %q) ok = false, want true", tc.resource, tc.action)
			}
		})
	}
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func TestGeneratedOperationsAreCompleteAndLimitedToSelectedResources(t *testing.T) {
	allowedResources := map[string]bool{
		"notification": true,
		"organization": true,
		"package":      true,
		"issue":        true,
		"repository":   true,
		"user":         true,
	}

	for i, op := range GeneratedOperations {
		if op.Resource == "" {
			t.Fatalf("GeneratedOperations[%d] has empty resource: %#v", i, op)
		}
		if op.Action == "" {
			t.Fatalf("GeneratedOperations[%d] has empty action: %#v", i, op)
		}
		if op.Method == "" {
			t.Fatalf("GeneratedOperations[%d] has empty method: %#v", i, op)
		}
		if op.Path == "" {
			t.Fatalf("GeneratedOperations[%d] has empty path: %#v", i, op)
		}
		if op.OperationID == "" {
			t.Fatalf("GeneratedOperations[%d] has empty operation ID: %#v", i, op)
		}
		if !allowedResources[op.Resource] {
			t.Fatalf("GeneratedOperations[%d] has unsupported resource %q: %#v", i, op.Resource, op)
		}
	}
}
