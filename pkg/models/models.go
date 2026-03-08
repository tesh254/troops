package models

// ModelConfig represents the execution parameters for a specific AI model.
// It defines which provider to use, the model identifier, and various
// hyperparameters that control the model's behavior and output.
type ModelConfig struct {
	// Provider is the identifier for the AI service (e.g., "openai", "anthropic").
	Provider string
	// Model is the name of the model as understood by the provider.
	Model string
	// Temperature controls the randomness of the output (0.0 to 1.0).
	Temperature float32
	// MaxTokens is the maximum number of tokens to generate in the response.
	MaxTokens int
	// Streaming indicates whether to stream the response as it is generated.
	Streaming bool
}

// Agent represents a specialized AI sub-agent designed to perform a specific task.
// It carries the necessary context, instructions, and model configuration
// required to execute its assigned task within the orchestration framework.
type Agent struct {
	// Name is the unique identifier for this agent instance.
	Name string
	// TaskType classifies the agent's work (e.g., "feature_dev", "unit_tests").
	TaskType string
	// SystemPrompt defines the foundational instructions and persona for the agent.
	SystemPrompt string
	// Task is the specific job or prompt the agent needs to execute.
	Task string
	// DependsOn lists the names of agents that must complete their work before this one.
	DependsOn []string
	// Model holds the resolution configuration for the LLM that will power this agent.
	Model ModelConfig
}
