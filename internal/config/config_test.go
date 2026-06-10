package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestPathUsesEnvConfigPathOverride(t *testing.T) {
	override := filepath.Join(t.TempDir(), "forgejo.json")

	got, err := Path(func(key string) string {
		if key == EnvConfigPath {
			return override
		}
		return ""
	})

	if err != nil {
		t.Fatalf("Path() error = %v", err)
	}
	if got != override {
		t.Fatalf("Path() = %q, want %q", got, override)
	}
}

func TestFileStoreSaveLoadRoundTripAndUnsetToken(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "config.json")
	store := FileStore{Path: path}
	want := Config{BaseURL: "https://forgejo.invalid", AccessToken: "secret-token"}

	if err := store.Save(want); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	got, err := store.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got != want {
		t.Fatalf("Load() = %#v, want %#v", got, want)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if !json.Valid(data) {
		t.Fatalf("saved config is not valid JSON: %q", string(data))
	}
	if len(data) == 0 || data[len(data)-1] != '\n' {
		t.Fatalf("saved config = %q, want trailing newline", string(data))
	}

	want.AccessToken = ""
	if err := store.Save(want); err != nil {
		t.Fatalf("Save() after unset error = %v", err)
	}
	got, err = store.Load()
	if err != nil {
		t.Fatalf("Load() after unset error = %v", err)
	}
	if got != want {
		t.Fatalf("Load() after unset = %#v, want %#v", got, want)
	}
}

func TestMaskToken(t *testing.T) {
	tests := []struct {
		name  string
		token string
		want  string
	}{
		{name: "empty", token: "", want: ""},
		{name: "short three", token: "abc", want: "***"},
		{name: "short four", token: "abcd", want: "****"},
		{name: "nine", token: "abcdefghi", want: "abcd…fghi"},
		{name: "long secret", token: "long-secret-1", want: "long…et-1"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := MaskToken(tt.token); got != tt.want {
				t.Fatalf("MaskToken(%q) = %q, want %q", tt.token, got, tt.want)
			}
		})
	}
}
