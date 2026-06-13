package docs_test

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestSkillFileDocumentsGenericForgejoCLIUsage(t *testing.T) {
	contentBytes, err := os.ReadFile("../../skills/forgejo-cli/SKILL.md")
	if err != nil {
		t.Fatalf("skills/forgejo-cli/SKILL.md should exist and be readable: %v", err)
	}
	content := strings.ReplaceAll(string(contentBytes), "\r\n", "\n")

	if !strings.HasPrefix(content, "---\n") {
		t.Fatal("SKILL.md should start with YAML frontmatter")
	}

	frontmatterEnd := strings.Index(content[len("---\n"):], "\n---")
	if frontmatterEnd == -1 {
		t.Fatal("SKILL.md should close YAML frontmatter")
	}
	frontmatter := content[len("---\n") : len("---\n")+frontmatterEnd]
	body := content[len("---\n")+frontmatterEnd+len("\n---"):]

	if !regexp.MustCompile(`(?m)^name:\s*\S+`).MatchString(frontmatter) {
		t.Error("frontmatter should include name")
	}
	descriptionPattern := regexp.MustCompile(`(?m)^description:\s*(.+)$`)
	descriptionMatch := descriptionPattern.FindStringSubmatch(frontmatter)
	if descriptionMatch == nil {
		t.Fatal("frontmatter should include description")
	}
	if !strings.HasPrefix(descriptionMatch[1], "Use when") {
		t.Errorf("description should start with Use when, got %q", descriptionMatch[1])
	}

	requiredBodySubstrings := []string{
		"forgejo config get-url",
		"forgejo config token-status",
		"forgejo issue",
		"forgejo repo",
		"forgejo user",
		"forgejo notification",
		"forgejo org",
		"forgejo package",
		"--query page=1",
		"--query limit=50",
		"--fields",
		"--fields-help",
		"only the fields needed",
		"Do not fetch `body` in issue lists",
		"Fetch issue detail only when",
	}
	for _, want := range requiredBodySubstrings {
		if !strings.Contains(body, want) {
			t.Errorf("SKILL.md body should mention %q", want)
		}
	}

	if !regexp.MustCompile(`(?is)(do not|never)\s+[^\n]*(reveal|expose)\s+[^\n]*tokens?`).MatchString(body) {
		t.Error("SKILL.md should warn not to reveal tokens")
	}

	forbiddenSubstrings := []string{
		"swagger.v1.json",
		"forgejo config set-url http://",
		"forgejo config set-url https://",
		"forgejo config set-url localhost",
		"forgejo config set-url 127.0.0.1",
	}
	for _, forbidden := range forbiddenSubstrings {
		if strings.Contains(content, forbidden) {
			t.Errorf("SKILL.md should not contain concrete Forgejo service address examples matching %q", forbidden)
		}
	}
	if strings.Contains(body, "forgejo config get-token") {
		t.Error("SKILL.md should not recommend forgejo config get-token for agent token checks; use token-status instead")
	}
}

func TestREADMEContainsHumanAndAgentUsage(t *testing.T) {
	contentBytes, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatalf("README.md should exist and be readable: %v", err)
	}
	content := strings.ReplaceAll(string(contentBytes), "\r\n", "\n")

	required := []string{
		"github.com/oduan/forgejo-cli",
		"forgejo config set-url <forgejo-base-url>",
		"forgejo config set-token <access-token>",
		"forgejo config token-status",
		"checksums-*.txt",
		"Only document `forgejo config set-url` examples with `<forgejo-base-url>`",
		"skills/forgejo-cli",
		".agents/skills/forgejo-cli",
		"Claude Code",
		"Codex",
		"OpenClaw",
		"Craft Agent",
		"--query page=1",
		"--query limit=50",
		"--fields title",
		"--fields-help",
		"only the fields needed",
		"Do not fetch issue bodies in list commands",
		"fetch the specific issue detail",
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
