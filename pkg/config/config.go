package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

// TaskConfig defines the model settings for a specific type of task.
// Each field is optional in the YAML configuration, allowing tasks
// to inherit settings from the global defaults when not specified.
type TaskConfig struct {
	// Provider overrides the default provider for this specific task.
	Provider string `yaml:"provider"`
	// Model specifies the exact model name for this task.
	Model string `yaml:"model"`
	// Temperature sets the task-specific sampling temperature.
	Temperature float32 `yaml:"temperature"`
	// MaxTokens limits the response length for this task.
	MaxTokens int `yaml:"max_tokens"`
	// Streaming determines if the task output should be streamed.
	Streaming *bool `yaml:"streaming"`
}

// ModelMapConfig represents the structure of the troops configuration file.
// It consists of a set of global defaults and a map of task-specific
// configurations that override those defaults.
type ModelMapConfig struct {
	// Defaults provides global fallback settings for all tasks.
	Defaults struct {
		// Provider is the global default AI service.
		Provider string `yaml:"provider"`
		// Streaming is the global default for streaming responses.
		Streaming bool `yaml:"streaming"`
		// Model is the global default model identifier.
		Model string `yaml:"model"`
	} `yaml:"defaults"`
	// Tasks maps task identifiers (e.g., "feature_dev") to their configurations.
	Tasks map[string]TaskConfig `yaml:"tasks"`
}

// LoadModelMap reads and parses a YAML configuration file from the specified path.
// It returns a ModelMapConfig pointer on success or an error if the file
// cannot be read or is invalid.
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
