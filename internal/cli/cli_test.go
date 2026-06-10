package cli

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestRunShowsHelpWithNoArgs(t *testing.T) {
	var stdout, stderr bytes.Buffer

	exitCode := Run(context.Background(), Options{
		Args:   []string{},
		Stdout: &stdout,
		Stderr: &stderr,
	})

	if exitCode != 0 {
		t.Fatalf("exit code = %d, want 0", exitCode)
	}
	if !strings.Contains(stdout.String(), "Usage: forgejo <command>") {
		t.Fatalf("stdout = %q, want usage text", stdout.String())
	}
	if stderr.Len() != 0 {
		t.Fatalf("stderr = %q, want empty", stderr.String())
	}
}
