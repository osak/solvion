package config

import (
	"fmt"
	"os"

	jsonv2 "encoding/json/v2"
)

type Config struct {
	Mastodon  MastodonConfig `json:"mastodon"`
	Zenn      ZennConfig     `json:"zenn"`
	OutputDir string         `json:"output_dir"`
}

type MastodonConfig struct {
	InstanceURL string `json:"instance_url"`
	AccessToken string `json:"access_token"`
	AccountID   string `json:"account_id"`
}

type ZennConfig struct {
	Username string `json:"username"`
}

// Load はJSONファイルから設定を読み込む。
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config file: %w", err)
	}
	var cfg Config
	if err := jsonv2.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parsing config file: %w", err)
	}
	return &cfg, nil
}
