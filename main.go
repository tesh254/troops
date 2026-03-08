package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/tesh254/troops/pkg/config"
	"github.com/tesh254/troops/pkg/resolver"
)

var (
	// apiBase is the OpenAI-compatible base URL for the LLM provider.
	apiBase string
	// apiKey is the secret key for authenticating with the LLM provider.
	apiKey string
	// provider is the default AI service provider (e.g., openai, anthropic).
	provider string
	// modelMapPath is the filesystem path to the YAML model mapping file.
	modelMapPath string
	// overrides contains user-provided task=model pairs to override settings at runtime.
	overrides []string
	// prompt is the task description provided for the agent to execute.
	prompt string
)

func main() {
	// rootCmd represents the base command when called without any subcommands.
	var rootCmd = &cobra.Command{
		Use:   "troops",
		Short: "Troops CLI - Orchestrate your AI agent army",
		Long: `Troops is a powerful CLI tool designed to orchestrate multiple AI sub-agents.
It uses a sophisticated model mapping system to automatically select the
best model and provider for each specific task type, ensuring optimal
performance and cost-efficiency.`,
	}

	// Persistent flags are available to every command within the application.
	rootCmd.PersistentFlags().StringVar(&apiBase, "api-base", "", "OpenAI-compatible API base URL")
	rootCmd.PersistentFlags().StringVar(&apiKey, "api-key", "", "API key")
	rootCmd.PersistentFlags().StringVar(&provider, "provider", "", "Default provider")
	rootCmd.PersistentFlags().StringVar(&modelMapPath, "model-map", "troops/models.yaml", "Path to model mapping file")
	rootCmd.PersistentFlags().StringArrayVar(&overrides, "override-model", []string{}, "Override model for task type (task_type=model_name)")

	// agentCmd groups together agent-related subcommands.
	var agentCmd = &cobra.Command{
		Use:   "agent",
		Short: "Manage and run agents",
	}

	// runCmd triggers the execution of a task using the agent orchestration logic.
	var runCmd = &cobra.Command{
		Use:   "run",
		Short: "Run a task with sub-agents",
		Long: `Resolves the best models for various sub-tasks based on the configured model map
and executes the provided prompt.`,
		Run: func(cmd *cobra.Command, args []string) {
			if prompt == "" {
				fmt.Println("Error: --prompt is required")
				os.Exit(1)
			}
			handleAgentRun(modelMapPath, overrides, provider, apiBase, apiKey, prompt)
		},
	}

	// Local flags only apply to the specific command.
	runCmd.Flags().StringVar(&prompt, "prompt", "", "Task prompt for the agent")
	runCmd.MarkFlagRequired("prompt")

	agentCmd.AddCommand(runCmd)
	rootCmd.AddCommand(agentCmd)

	// Execute adds all child commands to the root command and sets flags appropriately.
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

// handleAgentRun orchestrates the process of loading configuration, resolving models,
// and preparing the environment for agent execution.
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
