package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/tesh254/troops/pkg/config"
	"github.com/tesh254/troops/pkg/resolver"
)

type arrayFlags []string

func (i *arrayFlags) String() string {
	return strings.Join(*i, ", ")
}

func (i *arrayFlags) Set(value string) error {
	*i = append(*i, value)
	return nil
}

func main() {
	// Root flags
	apiBase := flag.String("api-base", "", "OpenAI-compatible API base URL")
	apiKey := flag.String("api-key", "", "API key")
	provider := flag.String("provider", "", "Default provider")
	modelMapPath := flag.String("model-map", "troops/models.yaml", "Path to model mapping file")

	var overrides arrayFlags
	flag.Var(&overrides, "override-model", "Override model for task type (task_type=model_name)")

	// Subcommand flags
	agentCmd := flag.NewFlagSet("agent", flag.ExitOnError)
	agentRunPrompt := agentCmd.String("prompt", "", "Task prompt for the agent")

	flag.Parse()

	args := flag.Args()
	if len(args) == 0 {
		printUsage()
		return
	}

	command := args[0]
	switch command {
	case "agent":
		if len(args) < 2 || args[1] != "run" {
			fmt.Println("Usage: troops agent run --prompt \"...\"")
			return
		}
		agentCmd.Parse(args[2:])
		if *agentRunPrompt == "" {
			fmt.Println("Error: --prompt is required for agent run")
			return
		}
		handleAgentRun(*modelMapPath, overrides, *provider, *apiBase, *apiKey, *agentRunPrompt)
	default:
		fmt.Printf("Unknown command: %s\n", command)
		printUsage()
	}
}

func printUsage() {
	fmt.Println("Troops CLI - Orchestrate your AI agent army")
	fmt.Println("\nUsage:")
	fmt.Println("  troops [flags] [command]")
	fmt.Println("\nCommands:")
	fmt.Println("  agent run    Run a task with sub-agents")
	fmt.Println("\nFlags:")
	flag.PrintDefaults()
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
