package workflow

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// Workflow represents a complete workflow definition
type Workflow struct {
	Name        string                 `yaml:"name"`
	Description string                 `yaml:"description"`
	Version     int                    `yaml:"version"`
	Triggers    []string               `yaml:"triggers"`
	Inputs      map[string]InputDef    `yaml:"inputs"`
	Context     ContextNeeds           `yaml:"context"`
	Steps       map[string]Step        `yaml:"steps"`
	Hooks       Hooks                  `yaml:"hooks"`
}

// InputDef defines a workflow input parameter
type InputDef struct {
	Type     string   `yaml:"type"`
	Required bool     `yaml:"required"`
	Default  any      `yaml:"default"`
	Prompt   string   `yaml:"prompt"`
	Values   []string `yaml:"values"` // For enum type
	Pattern  string   `yaml:"pattern"`
	Error    string   `yaml:"error"`
}

// ContextNeeds defines what context a workflow needs
type ContextNeeds struct {
	Needs []string    `yaml:"needs"`
	Git   GitContext  `yaml:"git"`
	Files FileContext `yaml:"files"`
	Env   EnvContext  `yaml:"env"`
}

// GitContext defines git context collection
type GitContext struct {
	Include        []string `yaml:"include"`
	Exclude        []string `yaml:"exclude"`
	MaxDiffLines   int      `yaml:"max_diff_lines"`
	IncludeHistory int      `yaml:"include_history"`
}

// FileContext defines file context collection
type FileContext struct {
	Include []string `yaml:"include"`
	Exclude []string `yaml:"exclude"`
	MaxSize string   `yaml:"max_size"`
}

// EnvContext defines environment variable collection
type EnvContext struct {
	Load   []string `yaml:"load"`
	Expose []string `yaml:"expose"`
}

// Step represents a single step in a workflow
type Step struct {
	// Common fields
	Type    string   `yaml:"type"` // ai, shell, gate, tool (default: ai)
	Needs   []string `yaml:"needs"`
	If      string   `yaml:"if"`
	Timeout string   `yaml:"timeout"`
	Retry   int      `yaml:"retry"`

	// AI step fields
	Model        string            `yaml:"model"`
	ContextNeeds []string          `yaml:"context_needs"`
	Prompt       string            `yaml:"prompt"`
	Temperature  float64           `yaml:"temperature"`
	MaxTokens    int               `yaml:"max_tokens"`
	Extract      ExtractionConfig  `yaml:"extract"`
	Output       map[string]string `yaml:"output"`

	// Shell step fields
	Run    string            `yaml:"run"`
	WorkDir string           `yaml:"workdir"`
	Env    map[string]string `yaml:"env"`
	OnFailure string         `yaml:"on_failure"`

	// Tool step fields
	Tool    string            `yaml:"tool"`
	Options map[string]any    `yaml:"options"`

	// Gate step fields
	GateOptions []string      `yaml:"gate_options"`
	OnNo         string       `yaml:"on_no"`
	OnModify     ModifyAction `yaml:"on_modify"`

	// Loop fields
	Foreach     string `yaml:"foreach"`
	Parallel    bool   `yaml:"parallel"`
	MaxParallel int    `yaml:"max_parallel"`

	// Always run (cleanup)
	Always bool `yaml:"always"`
}

// ExtractionConfig defines what to extract from AI responses
type ExtractionConfig struct {
	Decisions bool              `yaml:"decisions"`
	Concerns  bool              `yaml:"concerns"`
	Changes   bool              `yaml:"changes"`
	Custom    map[string]string `yaml:"custom"`
}

// ModifyAction defines what to do on gate modify
type ModifyAction struct {
	Step string `yaml:"step"`
}

// Hooks defines workflow lifecycle hooks
type Hooks struct {
	OnStart        []HookAction `yaml:"on_start"`
	OnStepComplete []HookAction `yaml:"on_step_complete"`
	OnFailure      []HookAction `yaml:"on_failure"`
	OnSuccess      []HookAction `yaml:"on_success"`
}

// HookAction defines a single hook action
type HookAction struct {
	Shell   string `yaml:"shell"`
	Model   string `yaml:"model"`
	Prompt  string `yaml:"prompt"`
	Then    Then   `yaml:"then"`
	Log     string `yaml:"log"`
	Notify  Notify `yaml:"notify"`
}

// Then defines post-action
type Then struct {
	Notify Notify `yaml:"notify"`
}

// Notify defines notification settings
type Notify struct {
	Channel string `yaml:"channel"`
	Message string `yaml:"message"`
}

// Load loads a workflow by name from .hive/workflows/
func Load(name string) (*Workflow, error) {
	// Try with and without .yaml extension
	paths := []string{
		filepath.Join(".hive", "workflows", name),
		filepath.Join(".hive", "workflows", name+".yaml"),
		filepath.Join(".hive", "workflows", name+".yml"),
	}

	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err == nil {
			return Parse(data)
		}
	}

	return nil, fmt.Errorf("workflow not found: %s", name)
}

// Parse parses YAML workflow data
func Parse(data []byte) (*Workflow, error) {
	var wf Workflow
	if err := yaml.Unmarshal(data, &wf); err != nil {
		return nil, fmt.Errorf("failed to parse workflow: %w", err)
	}

	// Set defaults
	if wf.Version == 0 {
		wf.Version = 1
	}

	// Set default step types
	for name, step := range wf.Steps {
		if step.Type == "" {
			// Infer type from other fields
			if step.Run != "" {
				step.Type = "shell"
			} else if step.Tool != "" {
				step.Type = "tool"
			} else if len(step.GateOptions) > 0 {
				step.Type = "gate"
			} else {
				step.Type = "ai"
			}
			wf.Steps[name] = step
		}
	}

	return &wf, nil
}

// List returns all available workflows in .hive/workflows/
func List() ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(".hive", "workflows"))
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, err
	}

	var workflows []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if strings.HasSuffix(name, ".yaml") || strings.HasSuffix(name, ".yml") {
			workflows = append(workflows, strings.TrimSuffix(name, filepath.Ext(name)))
		}
	}

	return workflows, nil
}

// Validate checks if a workflow is valid
func (w *Workflow) Validate() error {
	if w.Name == "" {
		return fmt.Errorf("workflow name is required")
	}

	if len(w.Steps) == 0 {
		return fmt.Errorf("workflow must have at least one step")
	}

	// Validate step names and dependencies
	stepNames := make(map[string]bool)
	for name := range w.Steps {
		stepNames[name] = true
	}

	for name, step := range w.Steps {
		// Check that all "needs" references exist
		for _, need := range step.Needs {
			if !stepNames[need] {
				return fmt.Errorf("step %q needs non-existent step %q", name, need)
			}
		}

		// Validate step type
		switch step.Type {
		case "ai", "shell", "gate", "tool":
			// valid
		default:
			return fmt.Errorf("step %q has invalid type %q", name, step.Type)
		}

		// Type-specific validation
		switch step.Type {
		case "ai":
			if step.Prompt == "" {
				return fmt.Errorf("ai step %q must have a prompt", name)
			}
		case "shell":
			if step.Run == "" {
				return fmt.Errorf("shell step %q must have a run command", name)
			}
		case "gate":
			if len(step.GateOptions) == 0 {
				return fmt.Errorf("gate step %q must have gate_options", name)
			}
		}
	}

	return nil
}

// GetExecutionOrder returns steps in dependency order
func (w *Workflow) GetExecutionOrder() ([]string, error) {
	// Build dependency graph
	inDegree := make(map[string]int)
	dependents := make(map[string][]string)

	for name := range w.Steps {
		inDegree[name] = 0
	}

	for name, step := range w.Steps {
		for _, need := range step.Needs {
			inDegree[name]++
			dependents[need] = append(dependents[need], name)
		}
	}

	// Topological sort using Kahn's algorithm
	var queue []string
	for name, degree := range inDegree {
		if degree == 0 {
			queue = append(queue, name)
		}
	}

	var result []string
	for len(queue) > 0 {
		// Dequeue
		name := queue[0]
		queue = queue[1:]
		result = append(result, name)

		// Reduce in-degree of dependents
		for _, dependent := range dependents[name] {
			inDegree[dependent]--
			if inDegree[dependent] == 0 {
				queue = append(queue, dependent)
			}
		}
	}

	if len(result) != len(w.Steps) {
		return nil, fmt.Errorf("workflow has circular dependencies")
	}

	return result, nil
}
