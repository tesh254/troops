package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/tesh254/troops/pkg/config"
	"github.com/tesh254/troops/pkg/resolver"
)

var (
	apiBase      string
	apiKey       string
	provider     string
	modelMapPath string
	overrides    []string
	prompt       string
)

func main() {
	var rootCmd = &cobra.Command{
		Use:   "troops",
		Short: "Troops CLI - Orchestrate your AI agent army",
	}

	// Root flags
	rootCmd.PersistentFlags().StringVar(&apiBase, "api-base", "", "OpenAI-compatible API base URL")
	rootCmd.PersistentFlags().StringVar(&apiKey, "api-key", "", "API key")
	rootCmd.PersistentFlags().StringVar(&provider, "provider", "", "Default provider")
	rootCmd.PersistentFlags().StringVar(&modelMapPath, "model-map", "troops/models.yaml", "Path to model mapping file")
	rootCmd.PersistentFlags().StringArrayVar(&overrides, "override-model", []string{}, "Override model for task type (task_type=model_name)")

	var agentCmd = &cobra.Command{
		Use:   "agent",
		Short: "Manage and run agents",
	}

	var runCmd = &cobra.Command{
		Use:   "run",
		Short: "Run a task with sub-agents",
		Run: func(cmd *cobra.Command, args []string) {
			if prompt == "" {
				fmt.Println("Error: --prompt is required")
				os.Exit(1)
			}
			handleAgentRun(modelMapPath, overrides, provider, apiBase, apiKey, prompt)
		},
	}

	runCmd.Flags().StringVar(&prompt, "prompt", "", "Task prompt for the agent")
	runCmd.MarkFlagRequired("prompt")

	agentCmd.AddCommand(runCmd)
	rootCmd.AddCommand(agentCmd)

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func handleAgentRun(modelMapPath string, overrides []string, defaultProvider, apiBase, apiKey, prompt string) {
	// Load config
	cfg, err := config.LoadModelMap(modelMapPath)
	if err != nil {
		if !os.IsNotExist(err) {
			fmt.Printf("Error loading model map: %v\n", err)
		}
		// Continue with nil cfg, resolver will use defaults
	}

	res := resolver.NewResolver(cfg, overrides, defaultProvider)

	// Example task types to demonstrate resolution
	taskTypes := []string{"feature_dev", "unit_tests", "qa_plan", "doc_gen", "unknown_task"}

	fmt.Println("Resolving models for sub-agents:")
	for _, tt := range taskTypes {
		mc := res.Resolve(tt)
		fmt.Printf("  Task: %-12s -> Provider: %-10s Model: %-20s (Temp: %.1f, Streaming: %v)\n",
			tt, mc.Provider, mc.Model, mc.Temperature, mc.Streaming)
	}

	fmt.Printf("\nExecuting prompt: %s\n", prompt)
	fmt.Printf("Using API Base: %s\n", apiBase)
	// Key is usually sensitive, just show presence
	if apiKey != "" {
		fmt.Println("API Key: [PROVIDED]")
	}
}
