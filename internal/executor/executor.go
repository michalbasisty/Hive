package executor

import (
	"fmt"
	"strings"
	"time"

	"github.com/hive/hive/internal/config"
	"github.com/hive/hive/internal/workflow"
)

// Executor runs workflows
type Executor struct {
	config *config.Config
}

// ExecutionResult contains the results of a workflow run
type ExecutionResult struct {
	Steps    map[string]StepResult
	Duration time.Duration
	Error    error
}

// StepResult contains the result of a single step
type StepResult struct {
	StepName string
	Output   string
	Variables map[string]any
	Duration time.Duration
	Error    error
}

// WorkflowContext holds the accumulated context during execution
type WorkflowContext struct {
	Variables  map[string]any
	Decisions  []Decision
	Concerns   []Concern
	Changes    []FileChange
	StepOutputs map[string]StepResult
}

// Decision represents a decision made during workflow
type Decision struct {
	ID         string
	Step       string
	What       string
	Why        string
	Timestamp  time.Time
}

// Concern represents an issue identified during workflow
type Concern struct {
	ID        string
	Step      string
	Severity  string
	What      string
	Where     string
	Suggested string
}

// FileChange represents a file modification
type FileChange struct {
	Path    string
	Type    string // created, modified, deleted
	Step    string
	Summary string
}

// New creates a new executor
func New(cfg *config.Config) *Executor {
	return &Executor{
		config: cfg,
	}
}

// Execute runs a workflow
func (e *Executor) Execute(wf *workflow.Workflow) (*ExecutionResult, error) {
	start := time.Now()

	// Validate workflow
	if err := wf.Validate(); err != nil {
		return nil, fmt.Errorf("workflow validation failed: %w", err)
	}

	// Get execution order
	order, err := wf.GetExecutionOrder()
	if err != nil {
		return nil, err
	}

	// Initialize context
	ctx := &WorkflowContext{
		Variables:   make(map[string]any),
		StepOutputs: make(map[string]StepResult),
	}

	result := &ExecutionResult{
		Steps: make(map[string]StepResult),
	}

	fmt.Printf("Executing %d step(s)...\n\n", len(order))

	// Execute steps in order
	for i, stepName := range order {
		step := wf.Steps[stepName]
		
		fmt.Printf("[%d/%d] %s ", i+1, len(order), stepName)
		if step.Model != "" {
			fmt.Printf("(%s)", step.Model)
		} else if step.Type != "ai" {
			fmt.Printf("(%s)", step.Type)
		}
		fmt.Println()

		stepResult := e.executeStep(stepName, step, ctx)
		result.Steps[stepName] = stepResult

		if stepResult.Error != nil {
			result.Error = fmt.Errorf("step %q failed: %w", stepName, stepResult.Error)
			if step.OnFailure != "continue" {
				break
			}
		}

		// Store output in context for future steps
		ctx.StepOutputs[stepName] = stepResult
		for varName, value := range stepResult.Variables {
			ctx.Variables[varName] = value
		}

		fmt.Printf("  ✓ Done (%v)\n", stepResult.Duration)
	}

	result.Duration = time.Since(start)
	return result, result.Error
}

func (e *Executor) executeStep(name string, step workflow.Step, ctx *WorkflowContext) StepResult {
	start := time.Now()
	result := StepResult{
		StepName:  name,
		Variables: make(map[string]any),
	}

	switch step.Type {
	case "ai":
		result = e.executeAIStep(name, step, ctx)
	case "shell":
		result = e.executeShellStep(name, step, ctx)
	case "gate":
		result = e.executeGateStep(name, step, ctx)
	case "tool":
		result = e.executeToolStep(name, step, ctx)
	default:
		result.Error = fmt.Errorf("unknown step type: %s", step.Type)
	}

	result.Duration = time.Since(start)
	return result
}

func (e *Executor) executeAIStep(name string, step workflow.Step, ctx *WorkflowContext) StepResult {
	result := StepResult{
		StepName:  name,
		Variables: make(map[string]any),
	}

	// Build prompt with context
	prompt := e.buildPrompt(step, ctx)

	// For now, just print what would be sent
	fmt.Printf("  → Model: %s\n", step.Model)
	fmt.Printf("  → Prompt length: %d chars\n", len(prompt))

	// In a real implementation, this would call the LLM
	// For now, simulate with placeholder
	result.Output = fmt.Sprintf("Simulated output for step %s", name)
	
	// Extract outputs
	for varName, outputKey := range step.Output {
		// Simple variable assignment for now
		if outputKey == fmt.Sprintf("$%s", varName) || outputKey == fmt.Sprintf("${%s}", varName) {
			result.Variables[varName] = result.Output
		}
	}

	return result
}

func (e *Executor) executeShellStep(name string, step workflow.Step, ctx *WorkflowContext) StepResult {
	result := StepResult{
		StepName:  name,
		Variables: make(map[string]any),
	}

	fmt.Printf("  → Command: %s\n", truncate(step.Run, 60))
	
	// Shell execution would go here
	// For now, just note it would run
	result.Output = fmt.Sprintf("Would execute: %s", step.Run)

	return result
}

func (e *Executor) executeGateStep(name string, step workflow.Step, ctx *WorkflowContext) StepResult {
	result := StepResult{
		StepName:  name,
		Variables: make(map[string]any),
	}

	fmt.Printf("  → Gate: %s\n", step.Prompt)
	fmt.Printf("  → Options: %v\n", step.GateOptions)

	// In interactive mode, this would prompt the user
	// For now, simulate
	result.Output = "approved"

	return result
}

func (e *Executor) executeToolStep(name string, step workflow.Step, ctx *WorkflowContext) StepResult {
	result := StepResult{
		StepName:  name,
		Variables: make(map[string]any),
	}

	fmt.Printf("  → Tool: %s\n", step.Tool)
	
	// Tool execution would go here
	result.Output = fmt.Sprintf("Would run tool: %s", step.Tool)

	return result
}

func (e *Executor) buildPrompt(step workflow.Step, ctx *WorkflowContext) string {
	var parts []string

	// Add context sections based on context_needs
	for _, need := range step.ContextNeeds {
		switch need {
		case "decisions":
			if len(ctx.Decisions) > 0 {
				parts = append(parts, "## Previous Decisions")
				for _, d := range ctx.Decisions {
					parts = append(parts, fmt.Sprintf("- %s: %s (Reason: %s)", d.Step, d.What, d.Why))
				}
			}
		case "concerns":
			if len(ctx.Concerns) > 0 {
				parts = append(parts, "## Concerns")
				for _, c := range ctx.Concerns {
					parts = append(parts, fmt.Sprintf("- [%s] %s", c.Severity, c.What))
				}
			}
		case "changes":
			if len(ctx.Changes) > 0 {
				parts = append(parts, "## Changes Made")
				for _, ch := range ctx.Changes {
					parts = append(parts, fmt.Sprintf("- %s: %s (%s)", ch.Path, ch.Summary, ch.Step))
				}
			}
		}
	}

	// Add the main prompt
	parts = append(parts, "## Task")
	parts = append(parts, step.Prompt)

	// Interpolate variables
	prompt := strings.Join(parts, "\n\n")
	prompt = e.interpolateVariables(prompt, ctx)

	return prompt
}

func (e *Executor) interpolateVariables(template string, ctx *WorkflowContext) string {
	result := template
	
	// Simple variable interpolation: {{$var}} or {{inputs.name}}
	for varName, value := range ctx.Variables {
		placeholder := fmt.Sprintf("{{%s}}", varName)
		result = strings.ReplaceAll(result, placeholder, fmt.Sprintf("%v", value))
		
		// Also try $var format
		placeholder2 := fmt.Sprintf("{{$%s}}", varName)
		result = strings.ReplaceAll(result, placeholder2, fmt.Sprintf("%v", value))
	}

	return result
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}
