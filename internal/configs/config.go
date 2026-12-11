package config

import (
	"encoding/json"
	"os"
)

type ConfigItem struct {
	Name         string `json:"name"`
	DefaultValue string `json:"default_value"`
}

type Config []ConfigItem

func (c Config) Get(name string) string {
	for _, item := range c {
		if item.Name == name {
			return item.DefaultValue
		}
	}

	return ""
}

func LoadConfig(path string) (Config, error) {
	file, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config

	if err := json.Unmarshal(file, &cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}
