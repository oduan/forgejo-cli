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
	}
	for _, forbidden := range forbiddenSubstrings {
		if strings.Contains(content, forbidden) {
			t.Errorf("README.md should not contain concrete development Forgejo service references matching %q", forbidden)
		}
	}

	urlPattern := regexp.MustCompile(`https?://[^\s)>"]+`)
	for _, url := range urlPattern.FindAllString(content, -1) {
		if !strings.HasPrefix(url, "https://github.com/oduan/forgejo-cli") {
			t.Errorf("README.md should not contain non-placeholder service URL %q", url)
		}
	}
}
