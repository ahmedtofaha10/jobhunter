package config

import (
	"encoding/json"
	"os"
)

type Config struct {
	Keywords      []string `json:"keywords"`
	Blocklist     []string `json:"blocklist"`
	MaxConcurrent int      `json:"max_concurrent"`
}

func Load(path string) (*Config, error) {
	file, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := json.Unmarshal(file, &cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}