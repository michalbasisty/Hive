# Getting Started with Hive

This guide will walk you through installing Hive, configuring it, and running your first workflow.

## Prerequisites

- **Go 1.21+** (for building from source)
- **Python 3.8+** (for LiteLLM integration)
- **API keys** for at least one LLM provider (Anthropic, OpenAI, etc.)

## Installation

### Option 1: Install from Source

```bash
# Clone the repository
$ git clone https://github.com/hive/hive.git
$ cd hive

# Build and install
$ go build -o hive .
$ mv hive $GOPATH/bin/
```

### Option 2: Using go install

```bash
$ go install github.com/hive/hive@latest
```

### Option 3: Download Binary

Download the latest release from the [releases page](https://github.com/hive/hive/releases).

### Verify Installation

```bash
$ hive --version
Hive v0.1.0
```

## Initial Setup

### 1. Configure LiteLLM

LiteLLM is required for multi-provider support. Install it:

```bash
$ pip install litellm
```

### 2. Configure User Settings

Create your user configuration file:

```bash
$ hive config init
```

Or manually create `~/.hive/config.yaml`:

```yaml
# ~/.hive/config.yaml

providers:
  anthropic:
    api_key: sk-ant-xxxxx
  openai:
    api_key: sk-xxxxx
  gemini:
    api_key: xxxxx
    
# Local models
ollama:
  base_url: http://localhost:11434
  models: [llama3, codellama, mistral]

# Personal defaults
defaults:
  model: claude-sonnet
  temperature: 0.7
  
# Budget limits
budget:
  daily: 10.00
  monthly: 100.00
  alert_threshold: 0.8

# LiteLLM settings  
litellm:
  cache: true
  cache_ttl: 3600
  retry_attempts: 3
```

### 3. Initialize Your First Project

Navigate to your project directory and initialize Hive:

```bash
$ cd my-project
$ hive init
```

This creates the `.hive/` directory structure:

```
my-project/
├── .hive/
│   ├── config.yaml              # Project settings
│   └── workflows/
│       └── example.yaml         # Example workflow
```

### 4. Configure Project Settings

Edit `.hive/config.yaml` for your project:

```yaml
# .hive/config.yaml

project:
  name: my-awesome-app
  description: Backend API service

# Override defaults for this project
defaults:
  model: gpt-4o

# What context to collect
context:
  git:
    enabled: true
    include: ["*.go", "*.yaml"]
    exclude: ["vendor/", "*_test.go"]
    max_diff_lines: 500
    
  files:
    include: ["README.md", "docs/"]
    max_file_size: 50kb
```

## Your First Workflow

Let's create a simple code review workflow.

### Create the Workflow

Create `.hive/workflows/hello.yaml`:

```yaml
name: hello
description: "My first Hive workflow"

triggers:
  - "hello"
  - "review my code"

inputs:
  target:
    type: string
    default: "."
    prompt: "What to review?"

context:
  needs: [git, files]
  git:
    include: ["*.go", "*.py", "*.js", "*.ts"]
  files:
    include: ["README.md"]

steps:
  analyze:
    model: claude-sonnet
    context_needs: [git, files]
    prompt: |
      Review this code and provide feedback on:
      1. Code quality issues
      2. Security concerns
      3. Performance considerations
      
      Be concise and actionable.
    extract:
      concerns: true
    output:
      analysis: $analysis

  summarize:
    model: gpt-4o-mini
    needs: [analyze]
    context_needs: [concerns]
    prompt: |
      Summarize these concerns in 3 bullet points:
      {{#each concerns}}
      - [{{severity}}] {{what}}
      {{/each}}
    output:
      summary: $summary
```

### Run the Workflow

```bash
# Interactive mode
$ hive

# Or run directly
$ hive run hello
```

## Interactive Shell

The interactive shell provides a conversational interface:

```
$ hive

┌─────────────────────────────────────────────────────────────────┐
│  Hive v0.1.0                                                    │
│                                                                 │
│  Project: my-project (Go)                                      │
│  Workflows: hello, deploy, review                              │
│  Providers: claude ✓, openai ✓                                 │
│                                                                 │
├─────────────────────────────────────────────────────────────────┤
│                                                                 │
│  You: hello                                                     │
│                                                                 │
│  Hive: Running workflow: hello                                  │
│                                                                 │
│        [1/2] analyze    claude-sonnet  ████████████ 100%       │
│        [2/2] summarize  gpt-4o-mini    ████████████ 100%       │
│                                                                 │
│        ✓ Workflow complete                                      │
│                                                                 │
│        Summary:                                                 │
│        • 1 medium security concern in auth.go                   │
│        • 2 performance issues identified                        │
│        • 1 code quality suggestion                              │
│                                                                 │
│  You: _                                                         │
│                                                                 │
└─────────────────────────────────────────────────────────────────┘
```

## Understanding Workflows

A workflow consists of:

1. **Metadata** - Name, description, triggers
2. **Inputs** - Variables collected before running
3. **Context** - What information to gather (git, files, env)
4. **Steps** - The actual work, executed in order

### Context Flow

```
┌─────────────────────────────────────────────────────────────┐
│  Context Collection                                          │
│  ├── Git diff                                                │
│  ├── File contents                                           │
│  └── Environment variables                                   │
└──────────────────────────┬──────────────────────────────────┘
                           │
                           ▼
┌─────────────────────────────────────────────────────────────┐
│  Step 1: Analyze                                             │
│  ├── Receives: git diff + files                              │
│  ├── Model: claude-sonnet                                    │
│  └── Extracts: decisions[], concerns[]                       │
└──────────────────────────┬──────────────────────────────────┘
                           │
                           ▼
┌─────────────────────────────────────────────────────────────┐
│  Step 2: Prioritize                                          │
│  ├── Receives: concerns[] (structured)                       │
│  ├── Model: gpt-4o-mini (cheap)                              │
│  └── Extracts: priorities[]                                  │
└──────────────────────────┬──────────────────────────────────┘
                           │
                           ▼
┌─────────────────────────────────────────────────────────────┐
│  Step 3: Report                                              │
│  ├── Receives: decisions[] + priorities[]                    │
│  ├── Model: ollama/llama3 (local)                            │
│  └── Output: Final report                                    │
└─────────────────────────────────────────────────────────────┘
```

## Next Steps

- Learn about [Configuration](./configuration) options
- Understand the [Context Engine](./context-engine)
- Explore the [Workflow Syntax](./workflow-syntax)
- See more [Examples](./examples)

## Troubleshooting

### LiteLLM not found

```
Error: LiteLLM not found
```

Install LiteLLM:
```bash
$ pip install litellm
```

### API key errors

```
Error: No API key found for anthropic
```

Add your API key to `~/.hive/config.yaml`:
```yaml
providers:
  anthropic:
    api_key: sk-ant-xxxxx
```

### Workflow not found

```
Error: Workflow "hello" not found
```

Check that the workflow file exists:
```bash
$ ls .hive/workflows/
$ hive workflows  # List available workflows
```

## Getting Help

- **Documentation**: You're reading it!
- **Issues**: [GitHub Issues](https://github.com/hive/hive/issues)
- **Discussions**: [GitHub Discussions](https://github.com/hive/hive/discussions)
