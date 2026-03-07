package resolver

import (
	"testing"

	"github.com/tesh254/troops/pkg/config"
)

func TestResolve(t *testing.T) {
	cfg := &config.ModelMapConfig{}
	cfg.Defaults.Provider = "openai"
	cfg.Defaults.Streaming = true
	cfg.Defaults.Model = "gpt-4o"
	cfg.Tasks = map[string]config.TaskConfig{
		"feature_dev": {
			Provider:    "openai",
			Model:       "gpt-4.1",
			Temperature: 0.4,
		},
		"unit_tests": {
			Model: "gpt-4o-mini",
		},
	}

	tests := []struct {
		name            string
		overrides       []string
		defaultProvider string
		taskType        string
		expectedModel   string
		expectedProv    string
	}{
		{
			name:          "Task config match",
			taskType:      "feature_dev",
			expectedModel: "gpt-4.1",
			expectedProv:  "openai",
		},
		{
			name:          "Task config partial match (uses default model)",
			taskType:      "unit_tests",
			expectedModel: "gpt-4o-mini",
			expectedProv:  "openai",
		},
		{
			name:          "Unknown task (uses defaults)",
			taskType:      "unknown",
			expectedModel: "gpt-4o",
			expectedProv:  "openai",
		},
		{
			name:          "CLI model override",
			overrides:     []string{"feature_dev=gpt-override"},
			taskType:      "feature_dev",
			expectedModel: "gpt-override",
			expectedProv:  "openai",
		},
		{
			name:            "CLI provider override",
			defaultProvider: "anthropic",
			taskType:        "feature_dev",
			expectedModel:   "gpt-4.1",
			expectedProv:    "anthropic",
		},
		{
			name:            "CLI both override",
			overrides:       []string{"feature_dev=claude-3"},
			defaultProvider: "anthropic",
			taskType:        "feature_dev",
			expectedModel:   "claude-3",
			expectedProv:    "anthropic",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := NewResolver(cfg, tt.overrides, tt.defaultProvider)
			mc := r.Resolve(tt.taskType)
			if mc.Model != tt.expectedModel {
				t.Errorf("expected model %s, got %s", tt.expectedModel, mc.Model)
			}
			if mc.Provider != tt.expectedProv {
				t.Errorf("expected provider %s, got %s", tt.expectedProv, mc.Provider)
			}
		})
	}
}
