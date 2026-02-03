package config

import (
	"encoding/json"
	"errors"
	"os"
)

var (
	ErrConfigNotFound = errors.New("config file not found")
	ErrInvalidConfig  = errors.New("invalid config file")
)

type Config struct {
	PackSizes []int `json:"pack_sizes"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, ErrConfigNotFound
		}
		return nil, err
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, ErrInvalidConfig
	}

	if len(cfg.PackSizes) == 0 {
		return nil, ErrInvalidConfig
	}

	return &cfg, nil
}
