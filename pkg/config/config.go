package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type TaskConfig struct {
	Provider    string  `yaml:"provider"`
	Model       string  `yaml:"model"`
	Temperature float32 `yaml:"temperature"`
	MaxTokens   int     `yaml:"max_tokens"`
	Streaming   *bool   `yaml:"streaming"`
}

type ModelMapConfig struct {
	Defaults struct {
		Provider  string `yaml:"provider"`
		Streaming bool   `yaml:"streaming"`
		Model     string `yaml:"model"`
	} `yaml:"defaults"`
	Tasks map[string]TaskConfig `yaml:"tasks"`
}

func LoadModelMap(path string) (*ModelMapConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg ModelMapConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
