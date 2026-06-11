package docs_test

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestREADMEContainsHumanAndAgentUsage(t *testing.T) {
	contentBytes, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatalf("README.md should exist and be readable: %v", err)
	}
	content := string(contentBytes)

	required := []string{
		"github.com/oduan/forgejo-cli",
		"forgejo config set-url <forgejo-base-url>",
		"forgejo config set-token <access-token>",
		"checksums-*.txt",
		"Only document `forgejo config set-url` examples with `<forgejo-base-url>`",
		"skills/forgejo-cli",
		".agents/skills/forgejo-cli",
		"Claude Code",
		"Codex",
		"OpenClaw",
		"Craft Agent",
	}
	for _, want := range required {
		if !strings.Contains(content, want) {
			t.Errorf("README.md should contain %q", want)
		}
	}

	forbiddenSubstrings := []string{
		"swagger.v1.json",
		"://git.",
		"forgejo config set-url http://",
		"forgejo config set-url https://",
		"forgejo config set-url localhost",
		"forgejo config set-url 127.0.0.1",
	}
	for _, forbidden := range forbiddenSubstrings {
		if strings.Contains(content, forbidden) {
			t.Errorf("README.md should not contain concrete development Forgejo service references matching %q", forbidden)
		}
	}

	setURLPattern := regexp.MustCompile(`forgejo config set-url\s+([^\s]+)`)
	matches := setURLPattern.FindAllStringSubmatch(content, -1)
	if len(matches) == 0 {
		t.Fatal("README.md should include at least one forgejo config set-url example")
	}
	for _, match := range matches {
		if match[1] != "<forgejo-base-url>" {
			t.Errorf("README.md should only document placeholder set-url examples, got %q", match[0])
		}
	}

	urlPattern := regexp.MustCompile(`https?://[^\s)>"]+`)
	for _, url := range urlPattern.FindAllString(content, -1) {
		if !strings.HasPrefix(url, "https://github.com/oduan/forgejo-cli") {
			t.Errorf("README.md should not contain non-placeholder service URL %q", url)
		}
	}
}
