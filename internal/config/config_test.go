package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad_ValidConfig(t *testing.T) {
	_ = t.Context()

	content := `{
		"mastodon": {
			"instance_url": "https://mastodon.social",
			"access_token": "token123",
			"account_id": "42"
		},
		"zenn": {
			"username": "testuser"
		},
		"output_dir": "/tmp/output"
	}`

	path := filepath.Join(os.TempDir(), "solvion_config_test.json")
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatalf("failed to write temp config: %v", err)
	}
	defer os.Remove(path)

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load() returned error: %v", err)
	}

	if cfg.Mastodon.InstanceURL != "https://mastodon.social" {
		t.Errorf("Mastodon.InstanceURL = %q, want %q", cfg.Mastodon.InstanceURL, "https://mastodon.social")
	}
	if cfg.Mastodon.AccessToken != "token123" {
		t.Errorf("Mastodon.AccessToken = %q, want %q", cfg.Mastodon.AccessToken, "token123")
	}
	if cfg.Mastodon.AccountID != "42" {
		t.Errorf("Mastodon.AccountID = %q, want %q", cfg.Mastodon.AccountID, "42")
	}
	if cfg.Zenn.Username != "testuser" {
		t.Errorf("Zenn.Username = %q, want %q", cfg.Zenn.Username, "testuser")
	}
	if cfg.OutputDir != "/tmp/output" {
		t.Errorf("OutputDir = %q, want %q", cfg.OutputDir, "/tmp/output")
	}
}

func TestLoad_FileNotFound(t *testing.T) {
	_ = t.Context()

	_, err := Load("/nonexistent/path/config.json")
	if err == nil {
		t.Fatal("Load() expected error for missing file, got nil")
	}
}

func TestLoad_InvalidJSON(t *testing.T) {
	_ = t.Context()

	content := `{ invalid json }`

	path := filepath.Join(os.TempDir(), "solvion_config_invalid_test.json")
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatalf("failed to write temp config: %v", err)
	}
	defer os.Remove(path)

	_, err := Load(path)
	if err == nil {
		t.Fatal("Load() expected error for invalid JSON, got nil")
	}
}
