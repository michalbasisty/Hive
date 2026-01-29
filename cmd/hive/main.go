package main

import (
	"fmt"
	"os"

	"github.com/hive/hive/internal/config"
	"github.com/hive/hive/internal/executor"
	"github.com/hive/hive/internal/workflow"
	"github.com/spf13/cobra"
)

var (
	version = "0.1.0-dev"
	commit  = "unknown"
	date    = "unknown"
)

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

var rootCmd = &cobra.Command{
	Use:   "hive",
	Short: "Hive - Context-Preserving AI Workflow Orchestrator",
	Long: `Hive eliminates copy-paste between AI tools by preserving context
across multi-step workflows.

Run 'hive init' to set up a new project, or 'hive run <workflow>' to execute
an existing workflow.`,
	SilenceUsage: true,
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print version information",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("Hive v%s (commit: %s, built: %s)\n", version, commit, date)
	},
}

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize a new Hive project",
	Long:  `Creates the .hive/ directory structure with default configuration.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return runInit()
	},
}

var runCmd = &cobra.Command{
	Use:   "run <workflow>",
	Short: "Run a workflow",
	Long:  `Execute a workflow defined in .hive/workflows/`,
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return runWorkflow(args[0])
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
	rootCmd.AddCommand(initCmd)
	rootCmd.AddCommand(runCmd)
}

func runInit() error {
	fmt.Println("🐝 Initializing Hive project...")

	// Create .hive directory structure
	dirs := []string{
		".hive/workflows",
		".hive/tools",
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("failed to create directory %s: %w", dir, err)
		}
	}

	// Create default config
	cfg := config.DefaultProjectConfig()
	if err := config.SaveProjectConfig(cfg); err != nil {
		return fmt.Errorf("failed to save project config: %w", err)
	}

	// Create example workflow
	exampleWorkflow := `name: hello-world
description: "A simple example workflow"

steps:
  greet:
    model: ollama/llama3
    prompt: |
      Say a friendly hello to the user.
      Keep it brief and warm.
`
	if err := os.WriteFile(".hive/workflows/hello-world.yaml", []byte(exampleWorkflow), 0644); err != nil {
		return fmt.Errorf("failed to create example workflow: %w", err)
	}

	fmt.Println("✓ Created .hive/ directory")
	fmt.Println("✓ Created .hive/config.yaml")
	fmt.Println("✓ Created .hive/workflows/hello-world.yaml")
	fmt.Println("")
	fmt.Println("Next steps:")
	fmt.Println("  1. Configure providers in ~/.hive/config.yaml")
	fmt.Println("  2. Run: hive run hello-world")

	return nil
}

func runWorkflow(name string) error {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Load workflow
	wf, err := workflow.Load(name)
	if err != nil {
		return fmt.Errorf("failed to load workflow: %w", err)
	}

	fmt.Printf("🐝 Running workflow: %s\n", wf.Name)
	if wf.Description != "" {
		fmt.Printf("   %s\n", wf.Description)
	}
	fmt.Println()

	// Create executor and run
	exec := executor.New(cfg)
	result, err := exec.Execute(wf)
	if err != nil {
		return fmt.Errorf("workflow failed: %w", err)
	}

	fmt.Printf("\n✓ Workflow completed in %v\n", result.Duration)
	return nil
}
