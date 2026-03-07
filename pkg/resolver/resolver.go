package resolver

import (
	"strings"

	"github.com/tesh254/troops/pkg/config"
	"github.com/tesh254/troops/pkg/models"
)

type Resolver struct {
	Config         *config.ModelMapConfig
	Overrides      map[string]string // task_type -> model_name
	DefaultProvider string
}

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
