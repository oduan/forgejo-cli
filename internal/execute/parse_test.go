package execute

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseInvocationParsesQueriesAndPositionals(t *testing.T) {
	got, err := ParseInvocation([]string{"owner", "repo", "--query", "state=open", "--query", "page=2"}, strings.NewReader(""))
	if err != nil {
		t.Fatalf("ParseInvocation() error = %v", err)
	}

	wantQuery := url.Values{"state": {"open"}, "page": {"2"}}
	if !equalStrings(got.PathArgs, []string{"owner", "repo"}) {
		t.Fatalf("PathArgs = %#v, want owner/repo", got.PathArgs)
	}
	if got.Query.Encode() != wantQuery.Encode() {
		t.Fatalf("Query = %q, want %q", got.Query.Encode(), wantQuery.Encode())
	}
	if got.BodySet {
		t.Fatalf("BodySet = true, want false")
	}
}

func TestParseInvocationRejectsInvalidQuery(t *testing.T) {
	_, err := ParseInvocation([]string{"--query", "state"}, strings.NewReader(""))
	if err == nil {
		t.Fatal("ParseInvocation() error = nil, want error")
	}
}

func TestParseInvocationReadsInlineBody(t *testing.T) {
	got, err := ParseInvocation([]string{"--body-json", `{"title":"hello"}`}, strings.NewReader(""))
	if err != nil {
		t.Fatalf("ParseInvocation() error = %v", err)
	}
	if !got.BodySet {
		t.Fatalf("BodySet = false, want true")
	}
	if string(got.Body) != `{"title":"hello"}` {
		t.Fatalf("Body = %q, want inline JSON", string(got.Body))
	}
}

func TestParseInvocationReadsBodyFromStdin(t *testing.T) {
	got, err := ParseInvocation([]string{"--body", "-"}, strings.NewReader(`{"title":"stdin"}`))
	if err != nil {
		t.Fatalf("ParseInvocation() error = %v", err)
	}
	if !got.BodySet {
		t.Fatalf("BodySet = false, want true")
	}
	if string(got.Body) != `{"title":"stdin"}` {
		t.Fatalf("Body = %q, want stdin body", string(got.Body))
	}
}

func TestParseInvocationRejectsBothBodyFlags(t *testing.T) {
	_, err := ParseInvocation([]string{"--body-json", `{}`, "--body", "-"}, strings.NewReader(`{}`))
	if err == nil {
		t.Fatal("ParseInvocation() error = nil, want error")
	}
}

func TestParseInvocationRejectsUnknownFlag(t *testing.T) {
	_, err := ParseInvocation([]string{"--unknown"}, strings.NewReader(""))
	if err == nil {
		t.Fatal("ParseInvocation() error = nil, want error")
	}
	if err.Error() != "unknown flag: --unknown" {
		t.Fatalf("error = %q, want unknown flag", err.Error())
	}
}

func TestParseInvocationRequiresStdinForBodyDash(t *testing.T) {
	_, err := ParseInvocation([]string{"--body", "-"}, nil)
	if err == nil {
		t.Fatal("ParseInvocation() error = nil, want error")
	}
	if err.Error() != "stdin is required for --body -" {
		t.Fatalf("error = %q, want stdin required", err.Error())
	}
}

func TestParseInvocationRejectsFlagAsQueryValue(t *testing.T) {
	_, err := ParseInvocation([]string{"--query", "--body-json", "{}"}, strings.NewReader(""))
	if err == nil {
		t.Fatal("ParseInvocation() error = nil, want error")
	}
	if err.Error() != "missing value for --query" {
		t.Fatalf("error = %q, want missing query value", err.Error())
	}
}

func TestParseInvocationRejectsFlagAsBodyJSONValue(t *testing.T) {
	_, err := ParseInvocation([]string{"--body-json", "--query"}, strings.NewReader(""))
	if err == nil {
		t.Fatal("ParseInvocation() error = nil, want error")
	}
	if err.Error() != "missing value for --body-json" {
		t.Fatalf("error = %q, want missing body-json value", err.Error())
	}
}

func TestParseInvocationReadsBodyFromFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "body.json")
	if err := os.WriteFile(path, []byte(`{"title":"file"}`), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	got, err := ParseInvocation([]string{"--body", "@" + path}, strings.NewReader(""))
	if err != nil {
		t.Fatalf("ParseInvocation() error = %v", err)
	}
	if !got.BodySet {
		t.Fatalf("BodySet = false, want true")
	}
	if string(got.Body) != `{"title":"file"}` {
		t.Fatalf("Body = %q, want file body", string(got.Body))
	}
}

func equalStrings(got, want []string) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}
