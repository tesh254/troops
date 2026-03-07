package models

type ModelConfig struct {
	Provider    string
	Model       string
	Temperature float32
	MaxTokens   int
	Streaming   bool
}

type Agent struct {
	Name         string
	TaskType     string
	SystemPrompt string
	Task         string
	DependsOn    []string
	Model        ModelConfig
}
