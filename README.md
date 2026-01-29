# Hive

**Context-Preserving AI Workflow Orchestrator**

*Eliminate the copy-paste. Keep the control.*

---

## The Problem

You're working with AI tools daily. The workflow looks like this:

```
You ──► Claude: "analyze this code for security issues"
     ◄── Claude: [2000 words of analysis]
     
You ──► GPT: "based on this analysis, write tests"
        [copy-paste the 2000 words]
        [lose some context in the process]
        [GPT asks clarifying questions Claude already answered]
     ◄── GPT: [test code]
     
You ──► aider: "implement these tests"
        [copy-paste again]
        [manually explain what Claude and GPT decided]
     ◄── aider: [commits code]
     
You ──► Claude: "review what was implemented"
        [copy-paste the diff]
        [try to remember what the original analysis said]
     ◄── Claude: [review]

Total time: 25 minutes
Context lost: ~40%
Your role: Human clipboard
```

**The problem isn't that you need multiple AIs. The problem is that context dies between them.**

---

## The Solution

Hive is a workflow engine that preserves context across AI interactions:

```
You ──► Hive: "review and test my auth code"

        ┌─────────────────────────────────────────────────────────┐
        │                                                         │
        │  [1/4] analyze (claude-sonnet)                         │
        │        Context in: git diff, file contents             │
        │        Context out: decisions, concerns, file map       │
        │        ✓ Complete (3.2s, $0.008)                       │
        │                                                         │
        │  [2/4] write-tests (gpt-4o)                            │
        │        Context in: decisions, concerns (structured)     │
        │        Context out: test files, coverage map           │
        │        ✓ Complete (2.1s, $0.004)                       │
        │                                                         │
        │  [3/4] implement (aider)                               │
        │        Context in: test files, original decisions      │
        │        Context out: changes made, files modified       │
        │        ✓ Complete (4.5s, $0.006)                       │
        │                                                         │
        │  [4/4] review (claude-sonnet)                          │
        │        Context in: ALL previous context + diff         │
        │        ✓ Complete (2.8s, $0.007)                       │
        │                                                         │
        └─────────────────────────────────────────────────────────┘

     ◄── Hive: "Done. Found 1 issue in review. See details?"

Total time: 3 minutes (hands-off)
Context preserved: 100%
Your role: Define process, approve results
```

---

## Core Principle: Context is Everything

### What Most "AI Orchestrators" Do (Wrong)

```
Step 1 output ──► raw text ──► Step 2 input

Problems:
- 2000 words of analysis becomes noise
- Key decisions buried in prose
- Next AI has to re-parse everything
- Context degrades with each step
```

### What Hive Does (Right)

```
Step 1 output ──► structured extraction ──► context store
                                                 │
                                                 ▼
                                    ┌─────────────────────┐
                                    │  Context Store      │
                                    │                     │
                                    │  decisions: [...]   │
                                    │  concerns: [...]    │
                                    │  files: [...]       │
                                    │  changes: [...]     │
                                    └─────────┬───────────┘
                                              │
                         relevant context ◄───┘
                                │
                                ▼
                         Step 2 input (focused, structured)
```

**Each step receives exactly the context it needs, structured for its task.**

---

## When to Use Hive (And When Not To)

### ✅ Use Hive When

| Scenario | Why Hive Helps |
|----------|----------------|
| **Repeatable workflows** | Define once, run many times with consistency |
| **Cost optimization** | Expensive model thinks, cheap model executes |
| **Multi-tool orchestration** | aider + claude-code + custom scripts |
| **Audit requirements** | Every step logged with full context |
| **Team processes** | Shared workflows, version controlled |
| **Verification workflows** | Two AIs cross-check each other |

### ❌ Don't Use Hive When

| Scenario | Better Alternative |
|----------|-------------------|
| **Simple one-shot tasks** | Just ask Claude directly |
| **Exploratory/unknown problems** | Interactive Claude Code session |
| **Quality over everything** | Single best model, full context |
| **Learning/understanding** | Conversation teaches you more than workflow |

**Hive is not "multi-AI is better." Hive is "when you need multi-step processes, preserve the context."**

---

## Architecture Overview

```
┌──────────────────────────────────────────────────────────────────────┐
│                              HIVE                                    │
├──────────────────────────────────────────────────────────────────────┤
│                                                                      │
│  ┌────────────────────────────────────────────────────────────────┐ │
│  │                    Interface Layer                              │ │
│  │                                                                 │ │
│  │    $ hive                     Interactive conversational shell  │ │
│  │    $ hive run deploy          Run workflow directly             │ │
│  │    $ hive init                Initialize project                │ │
│  │                                                                 │ │
│  └─────────────────────────────────┬──────────────────────────────┘ │
│                                    │                                 │
│  ┌─────────────────────────────────▼──────────────────────────────┐ │
│  │                    Context Engine (CORE)                        │ │
│  │                                                                 │ │
│  │    ┌─────────────┐  ┌─────────────┐  ┌─────────────────────┐  │ │
│  │    │  Collector  │  │   Store     │  │    Injector         │  │ │
│  │    │             │  │             │  │                     │  │ │
│  │    │  git diff   │  │  decisions  │  │  Build prompts      │  │ │
│  │    │  files      │  │  concerns   │  │  with relevant      │  │ │
│  │    │  env        │  │  changes    │  │  context only       │  │ │
│  │    │  step output│  │  errors     │  │                     │  │ │
│  │    └─────────────┘  └─────────────┘  └─────────────────────┘  │ │
│  │                                                                 │ │
│  └─────────────────────────────────┬──────────────────────────────┘ │
│                                    │                                 │
│  ┌─────────────────────────────────▼──────────────────────────────┐ │
│  │                    Workflow Engine                              │ │
│  │                                                                 │ │
│  │    Load .hive/workflows/*.yaml                                 │ │
│  │    Build execution DAG                                          │ │
│  │    Execute with context passing                                 │ │
│  │    Handle gates, retries, failures                              │ │
│  │                                                                 │ │
│  └─────────────────────────────────┬──────────────────────────────┘ │
│                                    │                                 │
│  ┌─────────────────────────────────▼──────────────────────────────┐ │
│  │                    LiteLLM Layer                                │ │
│  │                                                                 │ │
│  │    Unified API for: Claude, OpenAI, Gemini, Ollama, etc.       │ │
│  │    Built-in: cost tracking, caching, retries, fallbacks        │ │
│  │                                                                 │ │
│  └─────────────────────────────────┬──────────────────────────────┘ │
│                                    │                                 │
│  ┌─────────────────────────────────▼──────────────────────────────┐ │
│  │                    Tool Layer                                   │ │
│  │                                                                 │ │
│  │    Built-in:    git, files, shell, http                        │ │
│  │    Project:     .hive/tools/*.yaml                             │ │
│  │    External:    MCP bridge (optional)                          │ │
│  │    CLI tools:   aider, claude-code adapters                    │ │
│  │                                                                 │ │
│  └────────────────────────────────────────────────────────────────┘ │
│                                                                      │
└──────────────────────────────────────────────────────────────────────┘
```

---

## Project Structure

### Why Project-Local Config?

```
Benefits:
├── Version controlled    → Workflows in git, shared with team
├── Project-specific      → Different projects, different needs  
├── Portable              → Clone repo, workflows included
├── Discoverable          → ls .hive/workflows/ shows what's available
└── Familiar              → Like .github/, .vscode/, .docker/
```

### Directory Layout

```
my-project/
├── .hive/
│   ├── config.yaml              # Project settings (git-tracked)
│   ├── workflows/
│   │   ├── deploy.yaml          # Deployment workflow
│   │   ├── review.yaml          # Code review workflow
│   │   └── test.yaml            # Testing workflow
│   └── tools/                   # Project-specific tools (optional)
│       └── notify-slack.yaml
├── src/
├── go.mod
└── README.md

~/.hive/
├── config.yaml                  # User settings + API keys (NOT in git)
├── litellm.yaml                 # LiteLLM configuration
├── templates/                   # Workflow templates
└── cache/                       # Response cache
```

### Config Hierarchy

```
Priority (highest to lowest):

1. CLI flags           $ hive run deploy --model gpt-4o
2. Environment         $ HIVE_MODEL=gpt-4o hive run deploy
3. Project config      .hive/config.yaml (shared, git-tracked)
4. User config         ~/.hive/config.yaml (personal, secrets)
5. Defaults            Built into Hive
```

---

## Configuration Files

### User Config (~/.hive/config.yaml)

```yaml
# Personal settings - contains secrets - NOT in git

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

### Project Config (.hive/config.yaml)

```yaml
# Project settings - checked into git - NO secrets

project:
  name: my-awesome-app
  description: Backend API service

# Override defaults for this project
defaults:
  model: gpt-4o                    # This project prefers OpenAI
  
# What context to collect
context:
  git:
    enabled: true
    include: ["*.go", "*.yaml", "*.sql", "*.md"]
    exclude: ["vendor/", "node_modules/", "*.test.go"]
    max_diff_lines: 500
    
  files:
    include: ["README.md", "docs/", "api/"]
    max_file_size: 50kb
    
  env:
    load: [".env.example"]         # Load for reference (not secrets)
    expose: [DATABASE_URL, API_VERSION]

# Model routing for this project
routing:
  rules:
    # Security reviews always use Claude
    - match:
        step_name: ["*security*", "*auth*", "*vulnerability*"]
      model: claude-sonnet
      reason: "Security-critical analysis"
      
    # Simple formatting uses local
    - match:
        step_name: ["*format*", "*template*", "*boilerplate*"]
      model: ollama/llama3
      reason: "Cost optimization"
      
    # Code implementation uses aider
    - match:
        step_type: implement
        has_git: true
      tool: aider
      reason: "Git-aware editing"

# Workflow triggers (natural language)
triggers:
  deploy: 
    phrases: ["deploy", "ship it", "push to prod", "release"]
    workflow: deploy
  review:
    phrases: ["review", "check my code", "code review"]
    workflow: review
  test:
    phrases: ["test", "run tests", "check tests"]
    workflow: test

# Environment-specific settings
environments:
  staging:
    kubectl_context: staging-cluster
    require_approval: false
  production:
    kubectl_context: prod-cluster
    require_approval: true
```

---

## Context Engine (The Core)

### Context Data Model

```go
// The heart of Hive - structured context that flows between steps

type WorkflowContext struct {
    // ─────────────────────────────────────────────────────────
    // Source Context (collected at workflow start)
    // ─────────────────────────────────────────────────────────
    Git      GitContext           // Repository state
    Files    map[string]string    // Relevant file contents
    Env      map[string]string    // Environment variables
    
    // ─────────────────────────────────────────────────────────
    // Accumulated Context (grows during workflow)
    // ─────────────────────────────────────────────────────────
    Decisions  []Decision         // What was decided and why
    Concerns   []Concern          // Issues raised by any step
    Changes    []FileChange       // What was modified
    Errors     []StepError        // What went wrong
    
    // ─────────────────────────────────────────────────────────
    // Step Outputs (named variables)
    // ─────────────────────────────────────────────────────────
    Variables  map[string]any     // $analysis, $test_plan, etc.
    
    // ─────────────────────────────────────────────────────────
    // Workflow State
    // ─────────────────────────────────────────────────────────
    Summary    string             // Running summary of progress
    Steps      map[string]StepResult  // Results of completed steps
}

type Decision struct {
    ID        string    // Unique identifier
    Step      string    // Which step made this decision
    What      string    // "Use JWT for authentication"
    Why       string    // "Stateless, horizontally scalable"
    Model     string    // Which AI made this decision
    Timestamp time.Time
    Confidence float64  // How confident (for verification)
}

type Concern struct {
    ID        string
    Step      string
    Severity  string    // critical, high, medium, low
    What      string    // "SQL injection vulnerability in user.go:45"
    Where     string    // File and line if applicable
    Suggested string    // Suggested fix
    Resolved  bool      // Was it addressed?
    ResolvedBy string   // Which step resolved it
}

type FileChange struct {
    Path      string
    Type      string    // created, modified, deleted
    Step      string    // Which step made this change
    Summary   string    // Brief description
    Diff      string    // Actual diff (for review steps)
}
```

### Context Collection

```go
// Collect context at workflow start

func (e *ContextEngine) Collect(cfg ContextConfig) (*WorkflowContext, error) {
    ctx := &WorkflowContext{
        Variables: make(map[string]any),
        Steps:     make(map[string]StepResult),
    }
    
    // Collect git context
    if cfg.Git.Enabled {
        ctx.Git = e.collectGit(cfg.Git)
    }
    
    // Collect file contents
    for _, pattern := range cfg.Files.Include {
        files, _ := filepath.Glob(pattern)
        for _, f := range files {
            if e.shouldInclude(f, cfg.Files) {
                content, _ := os.ReadFile(f)
                ctx.Files[f] = string(content)
            }
        }
    }
    
    // Load environment
    for _, key := range cfg.Env.Expose {
        ctx.Env[key] = os.Getenv(key)
    }
    
    return ctx, nil
}
```

### Context Extraction (After Each Step)

```go
// Extract structured context from AI response

type ContextExtractor struct {
    model string  // Use cheap model for extraction
}

func (e *ContextExtractor) Extract(response string, schema ExtractionSchema) (ExtractedContext, error) {
    prompt := fmt.Sprintf(`
Extract structured information from this AI response.

Response:
%s

Extract into this JSON structure:
%s

Rules:
- Only extract what is explicitly stated
- decisions: concrete choices made (not suggestions)
- concerns: issues, risks, problems identified
- Be concise but preserve meaning

Return ONLY valid JSON.
`, response, schema.ToJSON())

    result, err := e.llm.Complete(prompt)
    if err != nil {
        return ExtractedContext{}, err
    }
    
    var extracted ExtractedContext
    json.Unmarshal([]byte(result), &extracted)
    return extracted, nil
}

// Example extraction schema
var AnalysisExtractionSchema = ExtractionSchema{
    Decisions: []FieldSpec{
        {Name: "what", Type: "string", Description: "The decision made"},
        {Name: "why", Type: "string", Description: "Reasoning behind it"},
    },
    Concerns: []FieldSpec{
        {Name: "severity", Type: "enum", Values: []string{"critical", "high", "medium", "low"}},
        {Name: "what", Type: "string", Description: "The concern"},
        {Name: "where", Type: "string", Description: "Location (file:line if applicable)"},
        {Name: "suggested", Type: "string", Description: "Suggested fix"},
    },
}
```

### Context Injection (Before Each Step)

```go
// Build prompt with relevant context for a step

func (e *ContextEngine) BuildPrompt(step *Step, ctx *WorkflowContext) string {
    var prompt strings.Builder
    
    // Add relevant context header
    if len(step.ContextNeeds) > 0 {
        prompt.WriteString("# Context\n\n")
        
        // Decisions (if step needs them)
        if contains(step.ContextNeeds, "decisions") && len(ctx.Decisions) > 0 {
            prompt.WriteString("## Decisions Made\n")
            for _, d := range ctx.Decisions {
                prompt.WriteString(fmt.Sprintf("- **%s**: %s (Reason: %s)\n", 
                    d.Step, d.What, d.Why))
            }
            prompt.WriteString("\n")
        }
        
        // Concerns (if step needs them)
        if contains(step.ContextNeeds, "concerns") {
            unresolved := filterUnresolved(ctx.Concerns)
            if len(unresolved) > 0 {
                prompt.WriteString("## Outstanding Concerns\n")
                for _, c := range unresolved {
                    prompt.WriteString(fmt.Sprintf("- [%s] %s\n", 
                        c.Severity, c.What))
                }
                prompt.WriteString("\n")
            }
        }
        
        // Changes (if step needs them)
        if contains(step.ContextNeeds, "changes") && len(ctx.Changes) > 0 {
            prompt.WriteString("## Changes Made\n")
            for _, ch := range ctx.Changes {
                prompt.WriteString(fmt.Sprintf("- %s: %s (%s)\n", 
                    ch.Path, ch.Summary, ch.Step))
            }
            prompt.WriteString("\n")
        }
        
        // Git diff (if step needs it)
        if contains(step.ContextNeeds, "git") {
            prompt.WriteString("## Git Changes\n```diff\n")
            prompt.WriteString(ctx.Git.Diff)
            prompt.WriteString("\n```\n\n")
        }
    }
    
    // Add variables
    prompt.WriteString("# Task\n\n")
    prompt.WriteString(e.interpolate(step.Prompt, ctx.Variables))
    
    return prompt.String()
}
```

---

## Workflow Definition

### Basic Structure

```yaml
# .hive/workflows/review.yaml

name: review
description: "Comprehensive code review with security focus"

# Natural language triggers
triggers:
  - "review"
  - "review my code"
  - "check {{target}} for issues"

# Inputs collected before running
inputs:
  target:
    type: string
    default: "."
    prompt: "What to review?"
  focus:
    type: enum
    values: [security, performance, all]
    default: all

# What context to collect
context:
  needs: [git, files]
  git:
    include: ["*.go"]
  files:
    include: ["README.md"]

# Steps
steps:
  analyze:
    model: claude-sonnet
    context_needs: [git, files]        # What context this step receives
    prompt: |
      Analyze this code for {{inputs.focus}} issues.
      
      Focus on:
      {{#if (eq inputs.focus "security")}}
      - Authentication/authorization flaws
      - Injection vulnerabilities
      - Data exposure risks
      {{else if (eq inputs.focus "performance")}}
      - N+1 queries
      - Memory leaks
      - Inefficient algorithms
      {{else}}
      - All of the above
      {{/if}}
    extract:                           # Structure to extract from response
      decisions: true
      concerns: true
    output:
      analysis: $analysis

  prioritize:
    model: gpt-4o-mini                 # Cheap model for simple task
    needs: [analyze]
    context_needs: [concerns]          # Only needs concerns, not full output
    prompt: |
      Prioritize these concerns by impact and effort.
      Return ordered list with quick wins first.
    output:
      priorities: $priorities

  summarize:
    model: ollama/llama3               # Free, just formatting
    needs: [prioritize]
    context_needs: [decisions, concerns]
    prompt: |
      Create a brief summary suitable for PR comment.
      Include top 3 concerns and recommended actions.
```

### Full Syntax Reference

```yaml
# Complete workflow definition syntax

# ─────────────────────────────────────────────────────────────────
# METADATA
# ─────────────────────────────────────────────────────────────────
name: workflow-name                    # Required: identifier
description: "What this workflow does" # Optional: shown in help
version: 1                             # Optional: for migrations

# ─────────────────────────────────────────────────────────────────
# TRIGGERS
# ─────────────────────────────────────────────────────────────────
triggers:
  - "exact phrase"
  - "phrase with {{variable}}"
  - pattern: "deploy to (staging|production)"
    extract:
      environment: "$1"

# ─────────────────────────────────────────────────────────────────
# INPUTS
# ─────────────────────────────────────────────────────────────────
inputs:
  simple_string:
    type: string
    default: "value"
    
  with_prompt:
    type: string
    required: true
    prompt: "Please provide X:"
    
  enum_type:
    type: enum
    values: [option1, option2, option3]
    default: option1
    
  boolean_type:
    type: bool
    default: false
    
  validated:
    type: string
    pattern: "^[a-z]+$"
    error: "Must be lowercase letters only"

# ─────────────────────────────────────────────────────────────────
# CONTEXT CONFIGURATION
# ─────────────────────────────────────────────────────────────────
context:
  needs: [git, files, env]             # What sources to collect
  
  git:
    include: ["*.go", "*.yaml"]
    exclude: ["vendor/", "*_test.go"]
    max_diff_lines: 500
    include_history: 5                 # Recent commits for context
    
  files:
    include: ["docs/", "README.md"]
    exclude: ["*.log"]
    max_size: 100kb
    
  env:
    expose: [DATABASE_URL, API_VERSION]

# ─────────────────────────────────────────────────────────────────
# STEPS
# ─────────────────────────────────────────────────────────────────
steps:

  # ─────────────────────────────────────────────────────────────
  # AI Step
  # ─────────────────────────────────────────────────────────────
  ai_step:
    model: claude-sonnet               # Which model to use
    context_needs: [git, decisions]    # What context to inject
    prompt: |
      Your prompt here.
      Variables: {{inputs.name}}, {{$previous_output}}
    temperature: 0.7                   # Optional: override default
    max_tokens: 4000                   # Optional: limit response
    extract:                           # What to extract from response
      decisions: true
      concerns: true
      custom:
        field_name: "description of what to extract"
    output:                            # Save to variables
      full: $step_output
      summary: $step_summary
    timeout: 60s
    retry: 2
    
  # ─────────────────────────────────────────────────────────────
  # Shell Step
  # ─────────────────────────────────────────────────────────────
  shell_step:
    type: shell
    run: |
      go test ./...
      echo "done"
    workdir: ./src                     # Optional: working directory
    env:                               # Additional env vars
      GOPROXY: "direct"
    timeout: 5m
    retry: 2
    on_failure: continue               # abort | continue | ask
    
  # ─────────────────────────────────────────────────────────────
  # Tool Step (aider, claude-code, etc.)
  # ─────────────────────────────────────────────────────────────
  tool_step:
    tool: aider
    context_needs: [decisions, concerns]
    prompt: |
      Implement the changes based on the analysis.
    options:
      auto_commit: true
      
  # ─────────────────────────────────────────────────────────────
  # Gate Step (Human Approval)
  # ─────────────────────────────────────────────────────────────
  approval:
    type: gate
    needs: [previous_step]
    prompt: |
      Review the changes:
      {{$changes_summary}}
      
      Proceed?
    options: [yes, no, modify]
    on_no: abort
    on_modify:
      step: modify_step
      
  # ─────────────────────────────────────────────────────────────
  # Conditional Step
  # ─────────────────────────────────────────────────────────────
  conditional:
    model: claude-sonnet
    if: "len(concerns.critical) > 0"   # Only run if condition met
    prompt: "Address critical concerns..."
    
  # ─────────────────────────────────────────────────────────────
  # Loop Step
  # ─────────────────────────────────────────────────────────────
  foreach_step:
    foreach: "{{$files_to_review}}"    # Array to iterate
    model: gpt-4o
    prompt: "Review file: {{item}}"
    parallel: true                     # Run iterations in parallel
    max_parallel: 3
    
  # ─────────────────────────────────────────────────────────────
  # Verification Step (Two AIs Cross-Check)
  # ─────────────────────────────────────────────────────────────
  primary:
    model: claude-sonnet
    prompt: "Solve this problem..."
    output:
      solution: $solution
      
  verify:
    model: gpt-4o                      # Different model
    needs: [primary]
    context_needs: []                  # Don't give it the solution approach
    prompt: |
      Check this solution for correctness:
      {{$solution}}
      
      Be critical. Find problems. Don't just agree.
    extract:
      concerns: true
      
  reconcile:
    model: claude-sonnet
    needs: [verify]
    if: "len(concerns) > 0"
    context_needs: [concerns]
    prompt: |
      Address these concerns about the solution:
      Original: {{$solution}}

  # ─────────────────────────────────────────────────────────────
  # Always-Run Step (Cleanup)
  # ─────────────────────────────────────────────────────────────
  cleanup:
    type: shell
    run: "rm -rf tmp/"
    always: true                       # Runs even if workflow fails

# ─────────────────────────────────────────────────────────────────
# DEPENDENCIES
# ─────────────────────────────────────────────────────────────────
# If not specified, steps run in order defined.
# Use 'needs' to create explicit dependencies.

# Execution order based on 'needs':
#
#   analyze ──┬──► test ──┬──► deploy
#             │           │
#   lint ─────┘           │
#             ┌───────────┘
#   security ─┘

# ─────────────────────────────────────────────────────────────────
# HOOKS
# ─────────────────────────────────────────────────────────────────
hooks:
  on_start:
    - shell: echo "Starting {{workflow.name}}..."
    - notify:
        channel: slack
        message: "Workflow started"
        
  on_step_complete:
    - log: "Step {{step.name}} completed in {{step.duration}}"
    
  on_failure:
    - model: ollama/llama3
      prompt: "Summarize this error briefly: {{error}}"
      then:
        notify:
          channel: slack
          message: "Failed: {{output}}"
          
  on_success:
    - notify:
        channel: slack
        message: "✅ {{workflow.name}} completed"
```

---

## LiteLLM Integration

### Why LiteLLM?

```
┌─────────────────────────────────────────────────────────────────┐
│                     Without LiteLLM                             │
│                                                                 │
│   You build:                                                    │
│   ├── Claude adapter (their API format)                        │
│   ├── OpenAI adapter (different format)                        │
│   ├── Gemini adapter (another format)                          │
│   ├── Ollama adapter (OpenAI-ish)                              │
│   ├── Cost tracking for each                                   │
│   ├── Retry logic for each                                     │
│   ├── Rate limit handling for each                             │
│   └── Caching for each                                         │
│                                                                 │
│   Time: 2-3 weeks                                               │
│   Maintenance: Forever                                          │
└─────────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────────┐
│                      With LiteLLM                               │
│                                                                 │
│   LiteLLM provides:                                             │
│   ├── Unified API (OpenAI-compatible)                          │
│   ├── 100+ providers supported                                 │
│   ├── Cost tracking built-in                                   │
│   ├── Retry logic built-in                                     │
│   ├── Rate limit handling built-in                             │
│   ├── Caching built-in                                         │
│   └── Fallback chains built-in                                 │
│                                                                 │
│   You build: Context engine + workflow engine                   │
│   Time saved: 2-3 weeks                                         │
└─────────────────────────────────────────────────────────────────┘
```

### Integration Approach

```
┌──────────────────────────────────────────────────────────────────┐
│                           Hive (Go)                              │
├──────────────────────────────────────────────────────────────────┤
│                                                                  │
│   ┌────────────────────────────────────────────────────────┐    │
│   │                  LiteLLM Client                         │    │
│   │                                                         │    │
│   │   Option A: Call Python directly (simple)              │    │
│   │   litellm.completion(model, messages)                  │    │
│   │                                                         │    │
│   │   Option B: LiteLLM Proxy (better performance)         │    │
│   │   POST http://localhost:4000/v1/chat/completions       │    │
│   │                                                         │    │
│   └───────────────────────────┬────────────────────────────┘    │
│                               │                                  │
│                               ▼                                  │
│   ┌────────────────────────────────────────────────────────┐    │
│   │                  LiteLLM (Python)                       │    │
│   │                                                         │    │
│   │   ┌─────────┐ ┌─────────┐ ┌─────────┐ ┌─────────┐     │    │
│   │   │ Claude  │ │ OpenAI  │ │ Gemini  │ │ Ollama  │     │    │
│   │   └─────────┘ └─────────┘ └─────────┘ └─────────┘     │    │
│   │                                                         │    │
│   │   Features: cost tracking, caching, retries, fallbacks │    │
│   │                                                         │    │
│   └────────────────────────────────────────────────────────┘    │
│                                                                  │
└──────────────────────────────────────────────────────────────────┘
```

### LiteLLM Configuration

```yaml
# ~/.hive/litellm.yaml

model_list:
  # Claude models
  - model_name: claude-sonnet
    litellm_params:
      model: claude-sonnet-4-20250514
      api_key: os.environ/ANTHROPIC_API_KEY
      
  - model_name: claude-opus
    litellm_params:
      model: claude-opus-4-20250514
      api_key: os.environ/ANTHROPIC_API_KEY

  # OpenAI models
  - model_name: gpt-4o
    litellm_params:
      model: gpt-4o
      api_key: os.environ/OPENAI_API_KEY
      
  - model_name: gpt-4o-mini
    litellm_params:
      model: gpt-4o-mini
      api_key: os.environ/OPENAI_API_KEY

  # Local models
  - model_name: ollama/llama3
    litellm_params:
      model: ollama/llama3
      api_base: http://localhost:11434
      
  - model_name: ollama/codellama
    litellm_params:
      model: ollama/codellama
      api_base: http://localhost:11434

# Fallback configuration
fallbacks:
  - claude-sonnet: [gpt-4o, ollama/llama3]
  - gpt-4o: [claude-sonnet, ollama/llama3]

# Caching
litellm_settings:
  cache: true
  cache_params:
    type: disk
    disk_cache_dir: ~/.hive/cache/litellm
  
  # Budget controls
  max_budget: 10.0              # Daily limit
  budget_duration: 24h
```

### Go Client

```go
package llm

import (
    "bytes"
    "encoding/json"
    "net/http"
)

type LiteLLMClient struct {
    baseURL string  // http://localhost:4000 or Python subprocess
    method  string  // "proxy" or "subprocess"
}

type CompletionRequest struct {
    Model       string            `json:"model"`
    Messages    []Message         `json:"messages"`
    Tools       []Tool            `json:"tools,omitempty"`
    Temperature float64           `json:"temperature,omitempty"`
    MaxTokens   int               `json:"max_tokens,omitempty"`
}

type CompletionResponse struct {
    Content   string     `json:"content"`
    ToolCalls []ToolCall `json:"tool_calls,omitempty"`
    Usage     Usage      `json:"usage"`
    Cost      float64    `json:"cost"`
    Model     string     `json:"model"`  // Actual model used
}

func (c *LiteLLMClient) Complete(req CompletionRequest) (*CompletionResponse, error) {
    if c.method == "proxy" {
        return c.callProxy(req)
    }
    return c.callSubprocess(req)
}

func (c *LiteLLMClient) callProxy(req CompletionRequest) (*CompletionResponse, error) {
    body, _ := json.Marshal(req)
    
    resp, err := http.Post(
        c.baseURL+"/v1/chat/completions",
        "application/json",
        bytes.NewReader(body),
    )
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()
    
    var result CompletionResponse
    json.NewDecoder(resp.Body).Decode(&result)
    return &result, nil
}

func (c *LiteLLMClient) callSubprocess(req CompletionRequest) (*CompletionResponse, error) {
    reqJSON, _ := json.Marshal(req)
    
    cmd := exec.Command("python", "-c", litellmScript, string(reqJSON))
    out, err := cmd.Output()
    if err != nil {
        return nil, err
    }
    
    var result CompletionResponse
    json.Unmarshal(out, &result)
    return &result, nil
}

const litellmScript = `
import litellm
import json
import sys

req = json.loads(sys.argv[1])

response = litellm.completion(
    model=req['model'],
    messages=req['messages'],
    tools=req.get('tools'),
    temperature=req.get('temperature', 0.7),
    max_tokens=req.get('max_tokens'),
)

result = {
    'content': response.choices[0].message.content,
    'tool_calls': [],
    'usage': {
        'input_tokens': response.usage.prompt_tokens,
        'output_tokens': response.usage.completion_tokens,
    },
    'cost': litellm.completion_cost(response),
    'model': response.model,
}

if response.choices[0].message.tool_calls:
    result['tool_calls'] = [
        {'name': tc.function.name, 'args': json.loads(tc.function.arguments)}
        for tc in response.choices[0].message.tool_calls
    ]

print(json.dumps(result))
`
```

---

## Tool System

### Built-in Tools

```go
var BuiltinTools = map[string]Tool{
    "read_file": {
        Name:        "read_file",
        Description: "Read contents of a file",
        Schema: Schema{
            "path": {Type: "string", Required: true},
        },
        Handler: func(ctx context.Context, args Args) (string, error) {
            content, err := os.ReadFile(args.String("path"))
            return string(content), err
        },
    },
    
    "write_file": {
        Name:        "write_file",
        Description: "Write content to a file",
        Schema: Schema{
            "path":    {Type: "string", Required: true},
            "content": {Type: "string", Required: true},
        },
        Handler: func(ctx context.Context, args Args) (string, error) {
            err := os.WriteFile(args.String("path"), []byte(args.String("content")), 0644)
            return "File written", err
        },
    },
    
    "shell": {
        Name:        "shell",
        Description: "Run a shell command",
        Schema: Schema{
            "command": {Type: "string", Required: true},
            "workdir": {Type: "string"},
        },
        Handler: func(ctx context.Context, args Args) (string, error) {
            cmd := exec.CommandContext(ctx, "sh", "-c", args.String("command"))
            if wd := args.String("workdir"); wd != "" {
                cmd.Dir = wd
            }
            out, err := cmd.CombinedOutput()
            return string(out), err
        },
    },
    
    "git_diff": {
        Name:        "git_diff",
        Description: "Get git diff",
        Schema: Schema{
            "staged": {Type: "boolean"},
            "path":   {Type: "string"},
        },
        Handler: func(ctx context.Context, args Args) (string, error) {
            cmdStr := "git diff"
            if args.Bool("staged") {
                cmdStr += " --staged"
            }
            if path := args.String("path"); path != "" {
                cmdStr += " -- " + path
            }
            out, err := exec.CommandContext(ctx, "sh", "-c", cmdStr).Output()
            return string(out), err
        },
    },
    
    "git_status": {
        Name:        "git_status",
        Description: "Get git status",
        Handler: func(ctx context.Context, args Args) (string, error) {
            out, err := exec.CommandContext(ctx, "git", "status", "--porcelain").Output()
            return string(out), err
        },
    },
}
```

### Project-Defined Tools

```yaml
# .hive/tools/notify-slack.yaml

name: notify-slack
description: "Send notification to Slack"

inputs:
  message:
    type: string
    required: true
  channel:
    type: string
    default: "#general"
  severity:
    type: enum
    values: [info, warning, error]
    default: info

run: |
  EMOJI=""
  case "{{inputs.severity}}" in
    info) EMOJI="ℹ️" ;;
    warning) EMOJI="⚠️" ;;
    error) EMOJI="🚨" ;;
  esac
  
  curl -X POST "${SLACK_WEBHOOK}" \
    -H "Content-Type: application/json" \
    -d '{
      "channel": "{{inputs.channel}}",
      "text": "'"${EMOJI}"' {{inputs.message}}"
    }'
```

```yaml
# .hive/tools/run-tests.yaml

name: run-tests
description: "Run project tests with coverage"

inputs:
  package:
    type: string
    default: "./..."
  coverage:
    type: bool
    default: true
  verbose:
    type: bool
    default: false

run: |
  ARGS=""
  {{#if inputs.coverage}}ARGS="$ARGS -cover"{{/if}}
  {{#if inputs.verbose}}ARGS="$ARGS -v"{{/if}}
  
  go test $ARGS {{inputs.package}}

outputs:
  coverage:
    pattern: "coverage: (\\d+\\.\\d+)%"
    type: float
```

### CLI Tool Adapters

```go
// Adapter for aider
type AiderAdapter struct {
    command string
    args    []string
}

func (a *AiderAdapter) Execute(ctx context.Context, prompt string, opts ToolOpts) (*ToolResult, error) {
    args := append(a.args, "--message", prompt)
    
    if opts.AutoCommit {
        args = append(args, "--yes-always")
    }
    if opts.NoGit {
        args = append(args, "--no-git")
    }
    
    cmd := exec.CommandContext(ctx, a.command, args...)
    cmd.Dir = opts.WorkDir
    
    out, err := cmd.CombinedOutput()
    
    return &ToolResult{
        Output:  string(out),
        Changes: a.detectChanges(opts.WorkDir),
    }, err
}

// Adapter for claude-code
type ClaudeCodeAdapter struct {
    command string
}

func (a *ClaudeCodeAdapter) Execute(ctx context.Context, prompt string, opts ToolOpts) (*ToolResult, error) {
    cmd := exec.CommandContext(ctx, a.command, "--print", prompt)
    cmd.Dir = opts.WorkDir
    
    out, err := cmd.CombinedOutput()
    
    return &ToolResult{
        Output: string(out),
    }, err
}
```

---

## CLI Interface

### Interactive Mode

```
$ hive

┌─────────────────────────────────────────────────────────────────┐
│  Hive v0.1.0                                                    │
│                                                                 │
│  Project: my-app (Go)                                          │
│  Workflows: deploy, review, test                               │
│  Providers: claude ✓, openai ✓, ollama ✓                       │
│                                                                 │
├─────────────────────────────────────────────────────────────────┤
│                                                                 │
│  You: review my code                                            │
│                                                                 │
│  Hive: Running workflow: review                                 │
│        Target: current directory                                │
│                                                                 │
│        ┌─ Progress ──────────────────────────────────────────┐ │
│        │ [1/3] analyze    claude-sonnet  ████████████░░ 75%  │ │
│        │ [2/3] prioritize gpt-4o-mini    waiting             │ │
│        │ [3/3] summarize  ollama/llama3  waiting             │ │
│        └─────────────────────────────────────────────────────┘ │
│                                                                 │
│        Analyzing code...                                        │
│        Found 2 security concerns, 1 performance issue           │
│                                                                 │
│  You: _                                                         │
│                                                                 │
└─────────────────────────────────────────────────────────────────┘
```

### Commands

```bash
# Interactive shell
$ hive

# Initialize project
$ hive init
$ hive init --template go-api

# Run workflows
$ hive run deploy
$ hive run deploy --environment production
$ hive run review --target ./src/auth

# Workflow management  
$ hive workflows                    # List available
$ hive workflows show deploy        # Show details
$ hive workflows new                # Create interactively
$ hive workflows edit deploy        # Open in editor
$ hive workflows validate           # Check all for errors

# Context inspection
$ hive context                      # Show what would be collected
$ hive context git                  # Show git context
$ hive context files                # Show file context

# History
$ hive history                      # Recent runs
$ hive history deploy               # Runs of specific workflow
$ hive history --today              # Today's runs
$ hive show run-abc123              # Details of specific run
$ hive replay run-abc123            # Re-run with same inputs

# Cost tracking
$ hive cost                         # Today's spending
$ hive cost --week                  # This week
$ hive cost --by-workflow           # Breakdown by workflow
$ hive cost --by-model              # Breakdown by model

# Configuration
$ hive config                       # Show effective config
$ hive config set default.model gpt-4o
$ hive config providers             # Show provider status
```

---

## Development Roadmap

### Phase 1: Foundation (Week 1-2)

| Task | Description | Days |
|------|-------------|------|
| Project structure | Go modules, CLI skeleton with Cobra | 1 |
| Config system | User + project config loading, hierarchy | 1 |
| LiteLLM integration | Python subprocess method | 2 |
| Basic workflow parser | YAML parsing, validation | 2 |
| Simple executor | Sequential step execution | 2 |

**Milestone:** Run a 2-step workflow with Claude

### Phase 2: Context Engine (Week 3-4)

| Task | Description | Days |
|------|-------------|------|
| Context collection | Git, files, env collectors | 2 |
| Context extraction | Parse AI responses for structure | 2 |
| Context injection | Build prompts with context | 2 |
| Variable system | $variables between steps | 1 |
| Context inspection | `hive context` command | 1 |

**Milestone:** Context flows between steps correctly

### Phase 3: Workflow Features (Week 5-6)

| Task | Description | Days |
|------|-------------|------|
| DAG scheduler | Parallel execution, dependencies | 2 |
| Gates | Human approval steps | 1 |
| Conditionals | if/unless logic | 1 |
| Loops | foreach iteration | 1 |
| Error handling | retry, on_failure | 1 |
| Tool system | Built-in tools, project tools | 2 |

**Milestone:** Complex workflows with branches and tools

### Phase 4: Interface (Week 7-8)

| Task | Description | Days |
|------|-------------|------|
| TUI shell | Bubble Tea interactive mode | 3 |
| Progress display | Real-time step status | 1 |
| History system | Run logs, replay | 2 |
| Cost tracking | Per-run, per-model costs | 1 |
| `hive init` | Project initialization | 1 |

**Milestone:** Polished interactive experience

### Phase 5: Polish (Week 9-10)

| Task | Description | Days |
|------|-------------|------|
| Documentation | README, workflow guide | 2 |
| Templates | Starter workflows | 1 |
| CLI tool adapters | aider, claude-code | 2 |
| Testing | Unit + integration tests | 2 |
| Release | Homebrew, binaries | 1 |

**Milestone:** v0.1.0 release

---

## Example Workflows

### 1. Security Review

```yaml
# .hive/workflows/security-review.yaml

name: security-review
description: "Comprehensive security review with two-AI verification"

triggers:
  - "security review"
  - "check security"
  - "audit {{target}}"

inputs:
  target:
    type: string
    default: "."

context:
  needs: [git, files]
  git:
    include: ["*.go", "*.py", "*.js", "*.ts"]
  files:
    include: ["**/auth/**", "**/security/**", "**/*secret*"]

steps:
  # Primary analysis with Claude (best at security reasoning)
  analyze:
    model: claude-sonnet
    context_needs: [git, files]
    prompt: |
      Perform a thorough security review of this code.
      
      Check for:
      1. Authentication/authorization flaws
      2. Injection vulnerabilities (SQL, command, XSS)
      3. Sensitive data exposure
      4. Cryptographic issues
      5. Security misconfigurations
      
      For each issue found, provide:
      - Severity (critical/high/medium/low)
      - Location (file:line)
      - Description
      - Exploitation scenario
      - Recommended fix
    extract:
      concerns: true
      decisions: true
    output:
      analysis: $security_analysis

  # Verification with different model
  verify:
    model: gpt-4o
    needs: [analyze]
    context_needs: [git]  # Fresh look, don't bias with Claude's analysis
    prompt: |
      Independent security review. Find issues Claude might have missed.
      
      Focus on:
      - Logic flaws
      - Race conditions
      - Edge cases in auth
      
      Check the same code but with different perspective.
    extract:
      concerns: true
    output:
      verification: $verification

  # Reconcile findings
  reconcile:
    model: claude-sonnet
    needs: [analyze, verify]
    context_needs: [concerns]  # All concerns from both
    prompt: |
      Combine and deduplicate security findings.
      Prioritize by:
      1. Severity
      2. Exploitability  
      3. Effort to fix
      
      Create final prioritized list.
    output:
      final: $final_report

  # Generate report
  report:
    model: ollama/llama3  # Free, just formatting
    needs: [reconcile]
    prompt: |
      Format this security report for a GitHub PR comment:
      {{$final_report}}
      
      Use markdown. Include severity badges.
```

### 2. Feature Implementation

```yaml
# .hive/workflows/implement-feature.yaml

name: implement
description: "AI-assisted feature implementation with review"

triggers:
  - "implement {{feature}}"
  - "build {{feature}}"
  - "add {{feature}}"

inputs:
  feature:
    type: string
    required: true
    prompt: "What feature to implement?"
  approach:
    type: enum
    values: [minimal, full, production]
    default: minimal

context:
  needs: [git, files]
  git:
    include: ["*.go"]
  files:
    include: ["README.md", "docs/architecture.md"]

steps:
  # Design phase (expensive model, complex reasoning)
  design:
    model: claude-opus
    context_needs: [git, files]
    prompt: |
      Design implementation for: {{inputs.feature}}
      
      Approach: {{inputs.approach}}
      
      Provide:
      1. Files to create/modify
      2. Key decisions and tradeoffs
      3. Step-by-step implementation plan
      4. Test strategy
      
      Consider existing codebase patterns.
    extract:
      decisions: true
    output:
      design: $design
      plan: $implementation_plan

  # Approval gate
  approve_design:
    type: gate
    needs: [design]
    prompt: |
      ## Proposed Design
      
      {{$design}}
      
      ## Implementation Plan
      
      {{$implementation_plan}}
      
      Proceed with implementation?

  # Implementation (aider for git-aware edits)
  implement:
    tool: aider
    needs: [approve_design]
    context_needs: [decisions]
    prompt: |
      Implement according to this plan:
      
      {{$implementation_plan}}
      
      Key decisions to follow:
      {{#each decisions}}
      - {{this.what}}: {{this.why}}
      {{/each}}

  # Test generation
  write_tests:
    model: claude-sonnet
    needs: [implement]
    context_needs: [changes]
    prompt: |
      Write tests for the new implementation.
      
      Files changed:
      {{#each changes}}
      - {{this.path}}: {{this.summary}}
      {{/each}}
      
      Include:
      - Unit tests for each new function
      - Integration test for the feature
      - Edge cases

  # Apply tests
  apply_tests:
    tool: aider
    needs: [write_tests]
    prompt: |
      Add these tests to the codebase:
      {{steps.write_tests.output}}

  # Run tests
  verify:
    type: shell
    needs: [apply_tests]
    run: go test ./...
    on_failure: ask

  # Final review
  review:
    model: claude-sonnet
    needs: [verify]
    context_needs: [decisions, changes, concerns]
    prompt: |
      Final review of the implementation.
      
      Check:
      - Does it match the design decisions?
      - Any issues introduced?
      - Is it production-ready?
```

### 3. Debug Workflow

```yaml
# .hive/workflows/debug.yaml

name: debug
description: "AI-assisted debugging"

triggers:
  - "debug"
  - "fix {{issue}}"
  - "why is {{issue}}"

inputs:
  issue:
    type: string
    required: true
    prompt: "Describe the issue:"
  error_log:
    type: string
    prompt: "Paste error log (optional):"

context:
  needs: [git, files]

steps:
  analyze:
    model: claude-sonnet
    context_needs: [git, files]
    prompt: |
      Debug this issue: {{inputs.issue}}
      
      {{#if inputs.error_log}}
      Error log:
      ```
      {{inputs.error_log}}
      ```
      {{/if}}
      
      Analyze:
      1. What is likely causing this?
      2. Where in the code is the problem?
      3. What's the root cause?
    extract:
      concerns: true
    output:
      analysis: $analysis
      likely_cause: $likely_cause
      location: $location

  propose_fix:
    model: claude-sonnet
    needs: [analyze]
    context_needs: [concerns]
    prompt: |
      Propose a fix for:
      
      Cause: {{$likely_cause}}
      Location: {{$location}}
      
      Provide:
      1. The fix (code changes)
      2. Why this fixes it
      3. Any side effects to watch for
    output:
      fix: $proposed_fix

  approve:
    type: gate
    needs: [propose_fix]
    prompt: |
      ## Analysis
      {{$analysis}}
      
      ## Proposed Fix
      {{$proposed_fix}}
      
      Apply this fix?

  apply:
    tool: aider
    needs: [approve]
    prompt: |
      Apply this fix:
      {{$proposed_fix}}

  verify:
    type: shell
    needs: [apply]
    run: go test ./...
```

---

## Success Metrics

### 6-Month Goals

| Metric | Target |
|--------|--------|
| GitHub stars | 1,000+ |
| Weekly active users | 500+ |
| Workflows run | 10,000+ |
| Context preservation rate | >90% |
| Average time saved per workflow | >10 min |

### Quality Metrics

| Metric | Target |
|--------|--------|
| Workflow success rate | >85% |
| Context extraction accuracy | >80% |
| User satisfaction (surveys) | >4/5 |
| Bug reports per week | <10 |

---

## Risk Mitigation

| Risk | Probability | Impact | Mitigation |
|------|-------------|--------|------------|
| LiteLLM breaks/changes | Medium | High | Abstraction layer, can swap |
| Context extraction unreliable | Medium | High | Fallback to raw output |
| Too complex for adoption | Medium | Medium | Great defaults, templates |
| Single AI often better | High | Medium | Honest docs about when to use |
| Provider API changes | Medium | Low | LiteLLM handles this |

---

## Next Steps

1. [ ] Initialize Go project with Cobra CLI
2. [ ] Implement config loading (user + project)
3. [ ] Create LiteLLM client wrapper
4. [ ] Build YAML workflow parser
5. [ ] Implement context collection (git, files)
6. [ ] Build context extraction system
7. [ ] Create basic executor (sequential)
8. [ ] Add DAG scheduler (parallel)
9. [ ] Build TUI with Bubble Tea
10. [ ] Create starter templates
11. [ ] Write documentation
12. [ ] Record demo
13. [ ] Launch on GitHub + HN