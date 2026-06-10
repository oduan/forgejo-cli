package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

const EnvConfigPath = "FORGEJO_CLI_CONFIG"

type Config struct {
	BaseURL     string `json:"base_url"`
	AccessToken string `json:"access_token"`
}

type FileStore struct {
	Path string
}

func Path(getenv func(string) string) (string, error) {
	if getenv != nil {
		if override := getenv(EnvConfigPath); override != "" {
			return override, nil
		}
	}

	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "forgejo-cli", "config.json"), nil
}

func (s FileStore) Load() (Config, error) {
	if s.Path == "" {
		return Config{}, errors.New("config path is empty")
	}

	data, err := os.ReadFile(s.Path)
	if err != nil {
		return Config{}, err
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (s FileStore) Save(cfg Config) error {
	if s.Path == "" {
		return errors.New("config path is empty")
	}

	if err := os.MkdirAll(filepath.Dir(s.Path), 0o700); err != nil {
		return err
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')

	if err := os.WriteFile(s.Path, data, 0o600); err != nil {
		return err
	}
	return os.Chmod(s.Path, 0o600)
}

func MaskToken(token string) string {
	if token == "" {
		return ""
	}
	if len(token) <= 4 {
		return string(repeatRune('*', len(token)))
	}
	return token[:4] + "…" + token[len(token)-4:]
}

func repeatRune(r rune, n int) []rune {
	out := make([]rune, n)
	for i := range out {
		out[i] = r
	}
	return out
}
