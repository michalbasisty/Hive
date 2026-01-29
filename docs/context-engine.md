# Context Engine

The Context Engine is the heart of Hive. It ensures that context flows between workflow steps without degradation, giving each AI exactly what it needs in a structured format.

## Overview

```
┌─────────────────────────────────────────────────────────────────┐
│                        Context Engine                            │
│                                                                  │
│   ┌─────────────┐   ┌─────────────┐   ┌─────────────────────┐  │
│   │  Collector  │──►│   Store     │──►│    Injector         │  │
│   │             │   │             │   │                     │  │
│   │  git diff   │   │  decisions  │   │  Build prompts      │  │
│   │  files      │   │  concerns   │   │  with relevant      │  │
│   │  env        │   │  changes    │   │  context only       │  │
│   │  step output│   │  errors     │   │                     │  │
│   └─────────────┘   └─────────────┘   └─────────────────────┘  │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
```

## Context Data Model

The context is a structured data model that grows during workflow execution:

```go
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
```

### Decision

Represents a decision made by an AI step:

```go
type Decision struct {
    ID         string    // Unique identifier (e.g., "dec-001")
    Step       string    // Which step made this decision
    What       string    // "Use JWT for authentication"
    Why        string    // "Stateless, horizontally scalable"
    Model      string    // Which AI made this decision
    Timestamp  time.Time
    Confidence float64   // How confident (for verification)
}
```

**Example:**
```yaml
{
  "id": "dec-001",
  "step": "analyze",
  "what": "Use bcrypt for password hashing",
  "why": "Industry standard, secure against rainbow tables",
  "model": "claude-sonnet",
  "timestamp": "2024-01-15T10:30:00Z",
  "confidence": 0.95
}
```

### Concern

Represents an issue or risk identified by a step:

```go
type Concern struct {
    ID         string    // Unique identifier
    Step       string    // Which step identified this
    Severity   string    // critical, high, medium, low
    What       string    // "SQL injection vulnerability in user.go:45"
    Where      string    // File and line if applicable
    Suggested  string    // Suggested fix
    Resolved   bool      // Was it addressed?
    ResolvedBy string    // Which step resolved it
}
```

**Example:**
```yaml
{
  "id": "cnc-001",
  "step": "analyze",
  "severity": "high",
  "what": "SQL injection vulnerability",
  "where": "user.go:45",
  "suggested": "Use parameterized queries",
  "resolved": false,
  "resolved_by": ""
}
```

### FileChange

Represents a file modification:

```go
type FileChange struct {
    Path      string    // File path
    Type      string    // created, modified, deleted
    Step      string    // Which step made this change
    Summary   string    // Brief description
    Diff      string    // Actual diff (for review steps)
}
```

## Context Collection

At the start of each workflow, Hive collects context from various sources:

### Git Context

```go
// Collect git context
ctx.Git = GitContext{
    Branch:        "main",
    Commit:        "abc123...",
    CommitMessage: "Add user authentication",
    Diff:          "...",  // Staged and unstaged changes
    Status:        GitStatus{...},
    RecentCommits: []Commit{...},  // Last N commits
}
```

Collected via:
```bash
git rev-parse --abbrev-ref HEAD      # Branch
git rev-parse HEAD                   # Commit
git log -1 --pretty=%B               # Commit message
git diff HEAD                        # Diff
git status --porcelain               # Status
git log --oneline -5                 # Recent commits
```

### File Context

```go
// Collect file contents
for _, pattern := range cfg.Files.Include {
    files, _ := filepath.Glob(pattern)
    for _, f := range files {
        if shouldInclude(f, cfg.Files) {
            content, _ := os.ReadFile(f)
            ctx.Files[f] = string(content)
        }
    }
}
```

Files are filtered by:
- Include/exclude patterns
- Maximum file size
- Binary file detection

### Environment Context

```go
// Load environment
for _, key := range cfg.Env.Expose {
    ctx.Env[key] = os.Getenv(key)
}

// Load .env files
for _, file := range cfg.Env.Load {
    loadDotEnv(file)
}
```

## Context Extraction

After each AI step, Hive extracts structured information from the response:

```
┌─────────────────────────────────────────────────────────────┐
│  AI Response                                                 │
│  ┌─────────────────────────────────────────────────────┐   │
│  │ After analyzing the code, I recommend:              │   │
│  │                                                     │   │
│  │ 1. Use bcrypt for password hashing (security best   │   │
│  │    practice)                                        │   │
│  │                                                     │   │
│  │ 2. Add rate limiting to prevent brute force (found  │   │
│  │    at auth.go:23)                                   │   │
│  │                                                     │   │
│  │ Concern: The current implementation stores          │   │
│  │ passwords in plaintext. HIGH SEVERITY.              │   │
│  └─────────────────────────────────────────────────────┘   │
└──────────────────────────┬──────────────────────────────────┘
                           │
                           ▼
┌─────────────────────────────────────────────────────────────┐
│  ContextExtractor (using cheap model)                        │
│  Prompt: "Extract decisions and concerns from this text"    │
└──────────────────────────┬──────────────────────────────────┘
                           │
                           ▼
┌─────────────────────────────────────────────────────────────┐
│  Extracted Context                                           │
│  ┌─────────────────────────────────────────────────────┐   │
│  │ decisions: [{                                       │   │
│  │   what: "Use bcrypt for password hashing",         │   │
│  │   why: "Security best practice"                     │   │
│  │ }]                                                  │   │
│  │ concerns: [{                                        │   │
│  │   severity: "high",                                 │   │
│  │   what: "Passwords stored in plaintext",           │   │
│  │   where: "auth.go"                                  │   │
│  │ }]                                                  │   │
│  └─────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────┘
```

### Extraction Schema

Define what to extract in your workflow:

```yaml
steps:
  analyze:
    model: claude-sonnet
    prompt: "..."
    extract:
      decisions: true          # Extract decisions
      concerns: true           # Extract concerns
      custom:                  # Custom fields
        estimated_effort: "Estimated effort in hours"
        files_to_modify: "List of files that need changes"
```

### Extraction Process

```go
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

    // Use a cheap, fast model for extraction
    result, err := e.llm.Complete(prompt, WithModel("gpt-4o-mini"))
    if err != nil {
        return ExtractedContext{}, err
    }
    
    var extracted ExtractedContext
    json.Unmarshal([]byte(result), &extracted)
    return extracted, nil
}
```

## Context Injection

Before each step, Hive builds a prompt with relevant context:

```
┌─────────────────────────────────────────────────────────────┐
│  Context Store                                               │
│  ┌─────────────────────────────────────────────────────┐   │
│  │ decisions: [...]                                    │   │
│  │ concerns: [...]                                     │   │
│  │ changes: [...]                                      │   │
│  │ git: {...}                                          │   │
│  │ files: {...}                                        │   │
│  └─────────────────────────────────────────────────────┘   │
└──────────────────────────┬──────────────────────────────────┘
                           │
                           ▼
┌─────────────────────────────────────────────────────────────┐
│  BuildPrompt(step)                                           │
│  context_needs: ["decisions", "concerns"]                   │
│                                                              │
│  # Context                                                   │
│                                                              │
│  ## Decisions Made                                           │
│  - **analyze**: Use bcrypt for password hashing             │
│    (Reason: Security best practice)                         │
│                                                              │
│  ## Outstanding Concerns                                     │
│  - [high] Passwords stored in plaintext                     │
│  - [medium] Missing rate limiting                           │
│                                                              │
│  # Task                                                      │
│                                                              │
│  Write tests based on these decisions...                    │
└─────────────────────────────────────────────────────────────┘
```

### Context Needs

Each step declares what context it needs:

```yaml
steps:
  analyze:
    context_needs: [git, files]       # Initial context
    
  prioritize:
    needs: [analyze]
    context_needs: [concerns]         # Only needs concerns
    
  implement:
    needs: [prioritize]
    context_needs: [decisions, concerns, git]  # Multiple types
```

Available context types:

| Type | Description |
|------|-------------|
| `git` | Git diff, branch, commit |
| `files` | File contents from context.files |
| `decisions` | Decisions from previous steps |
| `concerns` | Outstanding concerns |
| `changes` | File changes made so far |
| `errors` | Errors from previous steps |
| `all` | Everything |

### Prompt Building

```go
func (e *ContextEngine) BuildPrompt(step *Step, ctx *WorkflowContext) string {
    var prompt strings.Builder
    
    // Add relevant context header
    if len(step.ContextNeeds) > 0 {
        prompt.WriteString("# Context\n\n")
        
        // Decisions
        if contains(step.ContextNeeds, "decisions") && len(ctx.Decisions) > 0 {
            prompt.WriteString("## Decisions Made\n")
            for _, d := range ctx.Decisions {
                prompt.WriteString(fmt.Sprintf(
                    "- **%s**: %s (Reason: %s)\n", 
                    d.Step, d.What, d.Why))
            }
            prompt.WriteString("\n")
        }
        
        // Concerns (only unresolved)
        if contains(step.ContextNeeds, "concerns") {
            unresolved := filterUnresolved(ctx.Concerns)
            if len(unresolved) > 0 {
                prompt.WriteString("## Outstanding Concerns\n")
                for _, c := range unresolved {
                    prompt.WriteString(fmt.Sprintf(
                        "- [%s] %s\n", 
                        c.Severity, c.What))
                }
                prompt.WriteString("\n")
            }
        }
        
        // Changes
        if contains(step.ContextNeeds, "changes") && len(ctx.Changes) > 0 {
            prompt.WriteString("## Changes Made\n")
            for _, ch := range ctx.Changes {
                prompt.WriteString(fmt.Sprintf(
                    "- %s: %s (%s)\n", 
                    ch.Path, ch.Summary, ch.Step))
            }
            prompt.WriteString("\n")
        }
        
        // Git diff
        if contains(step.ContextNeeds, "git") {
            prompt.WriteString("## Git Changes\n```diff\n")
            prompt.WriteString(ctx.Git.Diff)
            prompt.WriteString("\n```\n\n")
        }
        
        // Files
        if contains(step.ContextNeeds, "files") && len(ctx.Files) > 0 {
            prompt.WriteString("## Files\n")
            for path, content := range ctx.Files {
                prompt.WriteString(fmt.Sprintf("### %s\n```\n%s\n```\n", path, content))
            }
        }
    }
    
    // Add the actual task
    prompt.WriteString("# Task\n\n")
    prompt.WriteString(interpolate(step.Prompt, ctx.Variables))
    
    return prompt.String()
}
```

## Variable System

Steps can save outputs to variables for use in later steps:

```yaml
steps:
  analyze:
    model: claude-sonnet
    prompt: "Analyze this code..."
    output:
      analysis: $full_analysis      # Save full response
      summary: $brief_summary       # Save summary
      
  report:
    model: gpt-4o-mini
    needs: [analyze]
    prompt: |
      Based on this analysis:
      {{$full_analysis}}
      
      Create a brief report.
```

### Variable Interpolation

Variables are interpolated using Handlebars-style syntax:

```yaml
# Input variables
{{inputs.name}}
{{inputs.target}}

# Step outputs
{{$analysis}}
{{$test_plan}}

# Context variables
{{context.git.branch}}
{{context.git.commit}}

# Step results
{{steps.analyze.duration}}
{{steps.analyze.cost}}

# Loop variables
{{item}}           # Current item in foreach
{{index}}          # Current index
```

### Conditional Logic

```yaml
prompt: |
  {{#if concerns.critical}}
  Critical concerns found! Address immediately.
  {{/if}}
  
  {{#each concerns}}
  - [{{severity}}] {{what}}
  {{/each}}
  
  {{#if (eq inputs.approach "minimal")}}
  Provide minimal implementation.
  {{else}}
  Provide full implementation.
  {{/if}}
```

## Context Inspection

Use the CLI to inspect context:

```bash
# Show what context would be collected
$ hive context

# Show specific context types
$ hive context git
$ hive context files
$ hive context all

# Show context for a specific workflow
$ hive context --workflow review

# Preview the prompt for a step
$ hive context --step analyze --preview-prompt
```

## Best Practices

### 1. Be Selective with Context Needs

**Good:**
```yaml
steps:
  prioritize:
    context_needs: [concerns]  # Only needs concerns
```

**Not ideal:**
```yaml
steps:
  prioritize:
    context_needs: [all]  # Includes unnecessary context
```

### 2. Extract Structured Data

Always use `extract` to capture decisions and concerns:

```yaml
steps:
  analyze:
    model: claude-sonnet
    prompt: "..."
    extract:
      decisions: true
      concerns: true
```

### 3. Filter Unresolved Concerns

Steps automatically receive only unresolved concerns. Mark concerns as resolved:

```yaml
steps:
  fix:
    model: claude-sonnet
    context_needs: [concerns]
    prompt: "Fix these concerns..."
    # After successful completion, concerns are marked resolved
```

### 4. Use Variables for Complex Data

```yaml
steps:
  design:
    model: claude-sonnet
    prompt: "Design this feature..."
    output:
      design_doc: $design       # Full document
      key_decisions: $decisions # Extracted decisions
      
  implement:
    model: claude-sonnet
    needs: [design]
    context_needs: [decisions]
    prompt: |
      Implement based on:
      {{$key_decisions}}
```

### 5. Context Size Limits

Be aware of context size:

```yaml
context:
  git:
    max_diff_lines: 500      # Limit diff size
  files:
    max_file_size: 50kb      # Skip large files
    max_total_size: 500kb    # Total limit
```
