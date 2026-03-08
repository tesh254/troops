package resolver

import (
	"strings"

	"github.com/tesh254/troops/pkg/config"
	"github.com/tesh254/troops/pkg/models"
)

// Resolver manages the selection of AI models based on task requirements,
// configuration files, and runtime CLI overrides. It implements the
// precedence logic that ensures the most specific settings are used.
type Resolver struct {
	// Config is the parsed YAML configuration containing defaults and task maps.
	Config *config.ModelMapConfig
	// Overrides is a map of task types to model names provided at runtime via CLI.
	Overrides map[string]string
	// DefaultProvider is the provider specified via CLI flag, which overrides config.
	DefaultProvider string
}

// NewResolver initializes a new Resolver with the given configuration and runtime overrides.
// It parses the override strings (format: "task_type=model_name") into an internal map.
func NewResolver(cfg *config.ModelMapConfig, overrides []string, defaultProvider string) *Resolver {
	overrideMap := make(map[string]string)
	for _, o := range overrides {
		parts := strings.SplitN(o, "=", 2)
		if len(parts) == 2 {
			overrideMap[parts[0]] = parts[1]
		}
	}

	return &Resolver{
		Config:          cfg,
		Overrides:       overrideMap,
		DefaultProvider: defaultProvider,
	}
}

// Resolve determines the final ModelConfig for a given task type by evaluating
// several sources in order of increasing precedence:
// 1. Hardcoded safe defaults (gpt-4o on OpenAI)
// 2. YAML global defaults
// 3. YAML task-specific configuration
// 4. CLI provider override (--provider flag)
// 5. CLI model override (--override-model flag)
func (r *Resolver) Resolve(taskType string) models.ModelConfig {
	// Start with safe defaults
	res := models.ModelConfig{
		Provider:    "openai",
		Model:       "gpt-4o",
		Temperature: 0.7,
		Streaming:   true,
	}

	if r.Config != nil {
		// Apply defaults from config
		if r.Config.Defaults.Provider != "" {
			res.Provider = r.Config.Defaults.Provider
		}
		res.Streaming = r.Config.Defaults.Streaming
		if r.Config.Defaults.Model != "" {
			res.Model = r.Config.Defaults.Model
		}

		// Apply task specific config
		if tc, ok := r.Config.Tasks[taskType]; ok {
			if tc.Provider != "" {
				res.Provider = tc.Provider
			}
			if tc.Model != "" {
				res.Model = tc.Model
			}
			if tc.Temperature != 0 {
				res.Temperature = tc.Temperature
			}
			if tc.MaxTokens != 0 {
				res.MaxTokens = tc.MaxTokens
			}
			if tc.Streaming != nil {
				res.Streaming = *tc.Streaming
			}
		}
	}

	// CLI provider override (if any)
	if r.DefaultProvider != "" {
		res.Provider = r.DefaultProvider
	}

	// CLI model overrides
	if modelOverride, ok := r.Overrides[taskType]; ok {
		res.Model = modelOverride
	}

	return res
}
