package docs_test

import (
	"os"
	"strings"
	"testing"
)

func TestWorkflowFilesDocumentCIAndReleaseAutomation(t *testing.T) {
	ci := readWorkflow(t, "../../.github/workflows/ci.yml")
	release := readWorkflow(t, "../../.github/workflows/release.yml")

	for _, want := range []string{
		"go test ./...",
		"go vet ./...",
		"go build ./cmd/forgejo",
	} {
		if !strings.Contains(ci, want) {
			t.Errorf("CI workflow should contain %q", want)
		}
	}

	for _, want := range []string{
		"tags:",
		"'v*'",
		"permissions:",
		"contents: write",
		"goos: linux",
		"goos: darwin",
		"goos: windows",
		"softprops/action-gh-release",
		"checksums",
	} {
		if !strings.Contains(release, want) {
			t.Errorf("Release workflow should contain %q", want)
		}
	}
}

func readWorkflow(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("workflow %s should exist and be readable: %v", path, err)
	}
	return string(content)
}
