package swagger

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/oduan/forgejo-cli/internal/registry"
)

func TestGenerateIncludesOnlySelectedTags(t *testing.T) {
	generated := generateFromFixture(t)

	expectOperation(t, generated, "user", "current", "userGetCurrent")
	expectOperation(t, generated, "repository", "get", "repoGet")
	expectOperation(t, generated, "issue", "list", "issueListIssues")
	expectOperation(t, generated, "issue", "create", "issueCreateIssue")

	for _, op := range generated.Operations {
		if op.OperationID == "adminCronList" || op.Resource == "admin" {
			t.Fatalf("admin operation should be excluded, got %#v", op)
		}
	}
}

func TestGenerateCapturesBasePathAliasesParamsBodyAndResponseFields(t *testing.T) {
	generated := generateFromFixture(t)

	if generated.APIBasePath != "/api/v1" {
		t.Fatalf("APIBasePath = %q, want /api/v1", generated.APIBasePath)
	}
	if generated.Aliases["repo"] != "repository" {
		t.Fatalf("repo alias = %q, want repository", generated.Aliases["repo"])
	}
	if generated.Aliases["org"] != "organization" {
		t.Fatalf("org alias = %q, want organization", generated.Aliases["org"])
	}

	repoGet := expectOperation(t, generated, "repository", "get", "repoGet")
	assertStrings(t, repoGet.PathParams, []string{"owner", "repo"})
	assertStrings(t, repoGet.ResponseFields, []string{"description", "full_name", "name"})

	userCurrent := expectOperation(t, generated, "user", "current", "userGetCurrent")
	assertStrings(t, userCurrent.ResponseFields, []string{"full_name", "id", "login"})

	issueList := expectOperation(t, generated, "issue", "list", "issueListIssues")
	assertStrings(t, issueList.PathParams, []string{"owner", "repo"})
	assertStrings(t, issueList.QueryParams, []string{"state"})
	assertStrings(t, issueList.ResponseFields, []string{"body", "id", "number", "state", "title", "updated_at"})
	if issueList.HasBody {
		t.Fatalf("issue list HasBody = true, want false")
	}

	issueCreate := expectOperation(t, generated, "issue", "create", "issueCreateIssue")
	assertStrings(t, issueCreate.ResponseFields, []string{"body", "id", "number", "state", "title", "updated_at"})
	if !issueCreate.HasBody {
		t.Fatalf("issue create HasBody = false, want true")
	}
}

func TestGenerateCapturesResponseFieldsFromAnySuccessCodeAndAllOf(t *testing.T) {
	input := `{
		"swagger":"2.0",
		"basePath":"/api/v1",
		"paths":{
			"/user":{"get":{
				"tags":["user"],
				"operationId":"userGetCurrent",
				"responses":{"202":{"description":"accepted","schema":{"allOf":[{"$ref":"#/definitions/BaseUser"},{"$ref":"#/definitions/UserDetails"}]}}}
			}}
		},
		"definitions":{
			"BaseUser":{"type":"object","properties":{"id":{"type":"integer"}}},
			"UserDetails":{"type":"object","properties":{"login":{"type":"string"}}}
		}
	}`

	generated, err := Generate(strings.NewReader(input))
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}
	op := expectOperation(t, generated, "user", "current", "userGetCurrent")
	assertStrings(t, op.ResponseFields, []string{"id", "login"})
}

func TestGenerateRejectsActionCollisions(t *testing.T) {
	input := `{
		"swagger":"2.0",
		"basePath":"/api/v1",
		"paths":{
			"/repos/{owner}/{repo}/issues":{"get":{"tags":["issue"],"operationId":"issueListIssues"}},
			"/issues/search":{"get":{"tags":["issue"],"operationId":"issueList"}}
		}
	}`

	_, err := Generate(strings.NewReader(input))
	if err == nil {
		t.Fatalf("Generate returned nil error, want collision error")
	}
	if !strings.Contains(err.Error(), "duplicate operation") && !strings.Contains(err.Error(), "collision") {
		t.Fatalf("Generate error = %q, want collision/duplicate message", err.Error())
	}
}

func TestRenderGoEmitsGeneratedRegistry(t *testing.T) {
	generated := generateFromFixture(t)

	var out bytes.Buffer
	if err := RenderGo(&out, generated); err != nil {
		t.Fatalf("RenderGo returned error: %v", err)
	}
	text := out.String()
	for _, want := range []string{
		"package registry",
		"const GeneratedAPIBasePath = \"/api/v1\"",
		"var GeneratedOperations = []Operation{",
		"OperationID: \"userGetCurrent\"",
		"OperationID: \"repoGet\"",
		"ResponseFields: []string{\"full_name\", \"id\", \"login\"}",
		"var GeneratedAliases = map[string]string{",
		"func Generated() (Registry, error)",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("RenderGo output missing %q:\n%s", want, text)
		}
	}
}

func generateFromFixture(t *testing.T) GeneratedRegistry {
	t.Helper()
	input, err := os.Open("testdata/minimal.swagger.json")
	if err != nil {
		t.Fatalf("open fixture: %v", err)
	}
	defer input.Close()

	generated, err := Generate(input)
	if err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}
	return generated
}

func expectOperation(t *testing.T, generated GeneratedRegistry, resource, action, operationID string) registry.Operation {
	t.Helper()
	for _, op := range generated.Operations {
		if op.Resource == resource && op.Action == action && op.OperationID == operationID {
			return op
		}
	}
	t.Fatalf("operation %s/%s %s not found in %#v", resource, action, operationID, generated.Operations)
	return registry.Operation{}
}

func assertStrings(t *testing.T, got, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}
