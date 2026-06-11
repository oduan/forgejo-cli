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
		"permissions:",
		"contents: read",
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
		"mkdir -p \"dist/$name\"",
		"actions/upload-artifact",
		"actions/download-artifact",
		"softprops/action-gh-release@v2",
		"checksums",
	} {
		if !strings.Contains(release, want) {
			t.Errorf("Release workflow should contain %q", want)
		}
	}

	if count := strings.Count(release, "softprops/action-gh-release@v2"); count != 1 {
		t.Errorf("Release workflow should publish through softprops/action-gh-release@v2 exactly once, got %d", count)
	}
	if !strings.Contains(release, "publish:") || !strings.Contains(release, "needs: build") {
		t.Error("Release workflow should have a single publish job that needs the matrix build job")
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
