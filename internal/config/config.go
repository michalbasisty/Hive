package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

// Config represents the complete merged configuration
type Config struct {
	Project  ProjectConfig  `mapstructure:"project"`
	Defaults DefaultsConfig `mapstructure:"defaults"`
	Context  ContextConfig  `mapstructure:"context"`
	Routing  RoutingConfig  `mapstructure:"routing"`
	Triggers TriggersConfig `mapstructure:"triggers"`
}

// ProjectConfig contains project metadata
type ProjectConfig struct {
	Name        string `mapstructure:"name"`
	Description string `mapstructure:"description"`
}

// DefaultsConfig contains default settings
type DefaultsConfig struct {
	Model       string  `mapstructure:"model"`
	Temperature float64 `mapstructure:"temperature"`
	MaxTokens   int     `mapstructure:"max_tokens"`
}

// ContextConfig defines what context to collect
type ContextConfig struct {
	Needs []string   `mapstructure:"needs"`
	Git   GitConfig  `mapstructure:"git"`
	Files FilesConfig `mapstructure:"files"`
	Env   EnvConfig  `mapstructure:"env"`
}

// GitConfig defines git context collection settings
type GitConfig struct {
	Enabled       bool     `mapstructure:"enabled"`
	Include       []string `mapstructure:"include"`
	Exclude       []string `mapstructure:"exclude"`
	MaxDiffLines  int      `mapstructure:"max_diff_lines"`
	IncludeHistory int     `mapstructure:"include_history"`
}

// FilesConfig defines file context collection settings
type FilesConfig struct {
	Include []string `mapstructure:"include"`
	Exclude []string `mapstructure:"exclude"`
	MaxSize string   `mapstructure:"max_size"`
}

// EnvConfig defines environment variable exposure
type EnvConfig struct {
	Load   []string `mapstructure:"load"`
	Expose []string `mapstructure:"expose"`
}

// RoutingConfig defines model routing rules
type RoutingConfig struct {
	Rules []RoutingRule `mapstructure:"rules"`
}

// RoutingRule defines a single routing rule
type RoutingRule struct {
	Match  RoutingMatch `mapstructure:"match"`
	Model  string       `mapstructure:"model"`
	Tool   string       `mapstructure:"tool"`
	Reason string       `mapstructure:"reason"`
}

// RoutingMatch defines matching criteria for routing
type RoutingMatch struct {
	StepName string `mapstructure:"step_name"`
	StepType string `mapstructure:"step_type"`
	HasGit   bool   `mapstructure:"has_git"`
}

// TriggersConfig maps natural language to workflows
type TriggersConfig map[string]TriggerDef

// TriggerDef defines a trigger configuration
type TriggerDef struct {
	Phrases  []string `mapstructure:"phrases"`
	Workflow string   `mapstructure:"workflow"`
}

// Load loads the merged configuration from all sources
func Load() (*Config, error) {
	cfg := &Config{}

	// Load user config from ~/.hive/config.yaml
	userConfig, err := loadUserConfig()
	if err != nil {
		// It's ok if user config doesn't exist
		userConfig = &Config{}
	}

	// Load project config from .hive/config.yaml
	projectConfig, err := loadProjectConfig()
	if err != nil {
		// It's ok if project config doesn't exist
		projectConfig = &Config{}
	}

	// Merge: project config overrides user config
	*cfg = mergeConfigs(*userConfig, *projectConfig)

	// Apply defaults for any unset values
	applyDefaults(cfg)

	return cfg, nil
}

func loadUserConfig() (*Config, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	v := viper.New()
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath(filepath.Join(home, ".hive"))

	if err := v.ReadInConfig(); err != nil {
		return nil, err
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

func loadProjectConfig() (*Config, error) {
	v := viper.New()
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath(".hive")

	if err := v.ReadInConfig(); err != nil {
		return nil, err
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

// DefaultProjectConfig returns a default project configuration
func DefaultProjectConfig() *Config {
	return &Config{
		Project: ProjectConfig{
			Name:        "my-project",
			Description: "Hive project",
		},
		Defaults: DefaultsConfig{
			Model:       "ollama/llama3",
			Temperature: 0.7,
			MaxTokens:   2000,
		},
		Context: ContextConfig{
			Needs: []string{"git", "files"},
			Git: GitConfig{
				Enabled:        true,
				Include:        []string{"*"},
				Exclude:        []string{"vendor/", "node_modules/", ".git/"},
				MaxDiffLines:   500,
				IncludeHistory: 5,
			},
			Files: FilesConfig{
				Include: []string{"README.md", "docs/"},
				Exclude: []string{"*.log", "*.tmp"},
				MaxSize: "100kb",
			},
			Env: EnvConfig{
				Load:   []string{".env.example"},
				Expose: []string{},
			},
		},
	}
}

// SaveProjectConfig saves the project configuration to .hive/config.yaml
func SaveProjectConfig(cfg *Config) error {
	content := fmt.Sprintf(`# Hive Project Configuration
# This file is tracked in git - do not put secrets here!

project:
  name: %s
  description: %s

# Default settings for this project
defaults:
  model: %s
  temperature: %.1f
  max_tokens: %d

# Context collection configuration
context:
  needs: [git, files]
  
  git:
    enabled: true
    include: ["*"]
    exclude: ["vendor/", "node_modules/", ".git/"]
    max_diff_lines: 500
    
  files:
    include: ["README.md", "docs/"]
    exclude: ["*.log"]
    max_size: 100kb
    
  env:
    load: [".env.example"]
    expose: []
`,
		cfg.Project.Name,
		cfg.Project.Description,
		cfg.Defaults.Model,
		cfg.Defaults.Temperature,
		cfg.Defaults.MaxTokens,
	)

	if err := os.MkdirAll(".hive", 0755); err != nil {
		return err
	}

	return os.WriteFile(".hive/config.yaml", []byte(content), 0644)
}

func mergeConfigs(user, project Config) Config {
	// Simple merge: project overrides user
	result := user

	if project.Project.Name != "" {
		result.Project.Name = project.Project.Name
	}
	if project.Project.Description != "" {
		result.Project.Description = project.Project.Description
	}
	if project.Defaults.Model != "" {
		result.Defaults.Model = project.Defaults.Model
	}
	if project.Defaults.Temperature != 0 {
		result.Defaults.Temperature = project.Defaults.Temperature
	}
	if project.Defaults.MaxTokens != 0 {
		result.Defaults.MaxTokens = project.Defaults.MaxTokens
	}

	return result
}

func applyDefaults(cfg *Config) {
	if cfg.Defaults.Model == "" {
		cfg.Defaults.Model = "ollama/llama3"
	}
	if cfg.Defaults.Temperature == 0 {
		cfg.Defaults.Temperature = 0.7
	}
	if cfg.Defaults.MaxTokens == 0 {
		cfg.Defaults.MaxTokens = 2000
	}
	if len(cfg.Context.Needs) == 0 {
		cfg.Context.Needs = []string{"git", "files"}
	}
}
