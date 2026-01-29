# Workflow Syntax Reference

Complete reference for Hive workflow definition files (`.hive/workflows/*.yaml`).

## File Structure

```yaml
# Metadata
name: workflow-name
description: "What this workflow does"
version: 1

# Triggers
triggers:
  - "phrase"
  - "phrase with {{variable}}"

# Inputs
inputs:
  variable_name:
    type: string
    default: "value"

# Context configuration
context:
  needs: [git, files]

# Steps
steps:
  step_name:
    model: claude-sonnet
    prompt: "..."

# Hooks
hooks:
  on_start: [...]
  on_success: [...]
```

## Metadata

### name
**Required.** Unique identifier for the workflow.

```yaml
name: security-review
```

### description
**Optional.** Human-readable description.

```yaml
description: "Comprehensive security review with two-AI verification"
```

### version
**Optional.** For workflow migrations.

```yaml
version: 1
```

## Triggers

Define natural language phrases that trigger the workflow.

### Simple Trigger

```yaml
triggers:
  - "review"
  - "review my code"
  - "check for issues"
```

### Variable Extraction

```yaml
triggers:
  - pattern: "review {{target}}"
    inputs:
      target:
        required: true
        
  - pattern: "deploy to (staging|production)"
    inputs:
      environment:
        pattern: "$1"  # Capture group
```

### Full Trigger Syntax

```yaml
triggers:
  deploy:
    phrases:
      - "deploy"
      - "ship it"
      - "push to {{environment}}"
    inputs:
      environment:
        type: enum
        values: [staging, production]
        default: staging
    confirm: "Deploy to {{environment}}?"
    workflow: deploy  # Optional: override workflow name
```

## Inputs

Define variables collected before workflow execution.

### Input Types

```yaml
inputs:
  # String
  name:
    type: string
    required: true
    prompt: "Enter your name:"
    
  # String with validation
  email:
    type: string
    pattern: "^[^@]+@[^@]+$"
    error: "Invalid email address"
    
  # Enum
  priority:
    type: enum
    values: [low, medium, high, critical]
    default: medium
    
  # Boolean
  dry_run:
    type: bool
    default: true
    prompt: "Run in dry-run mode?"
    
  # Number
  count:
    type: number
    min: 1
    max: 100
    default: 10
    
  # Array
  files:
    type: array
    item_type: string
    prompt: "Files to process (comma-separated):"
```

### Input Properties

| Property | Type | Description |
|----------|------|-------------|
| `type` | `string` | Input type (string, enum, bool, number, array) |
| `required` | `bool` | Whether input is required |
| `default` | `any` | Default value |
| `prompt` | `string` | Prompt shown to user |
| `pattern` | `string` | Regex pattern for validation |
| `error` | `string` | Error message for validation failure |
| `min` | `number` | Minimum value (for numbers) |
| `max` | `number` | Maximum value (for numbers) |
| `values` | `array` | Allowed values (for enum) |

## Context

Configure what context to collect at workflow start.

```yaml
context:
  needs: [git, files, env]  # What to collect
  
  git:
    enabled: true
    include: ["*.go", "*.js"]
    exclude: ["vendor/", "node_modules/"]
    max_diff_lines: 500
    include_history: 5
    
  files:
    include: ["README.md", "docs/"]
    exclude: ["*.tmp"]
    max_file_size: 50kb
    
  env:
    load: [".env.example"]
    expose: [API_VERSION, NODE_ENV]
```

### Git Context

| Property | Type | Default | Description |
|----------|------|---------|-------------|
| `enabled` | `bool` | `true` | Enable git context |
| `include` | `string[]` | `["*"]` | File patterns to include |
| `exclude` | `string[]` | `[]` | File patterns to exclude |
| `max_diff_lines` | `number` | `500` | Maximum diff lines |
| `include_history` | `number` | `0` | Recent commits to include |
| `include_untracked` | `bool` | `false` | Include untracked files |

### File Context

| Property | Type | Default | Description |
|----------|------|---------|-------------|
| `include` | `string[]` | `[]` | Files/directories to include |
| `exclude` | `string[]` | `[]` | Patterns to exclude |
| `max_file_size` | `string` | `50kb` | Maximum file size |
| `max_total_size` | `string` | `500kb` | Total size limit |

### Environment Context

| Property | Type | Default | Description |
|----------|------|---------|-------------|
| `load` | `string[]` | `[]` | .env files to load |
| `expose` | `string[]` | `[]` | Environment variables to expose |
| `mask` | `string[]` | `[]` | Variables to mask in logs |

## Steps

Steps define the actual work. There are several types:

1. [AI Step](#ai-step) - LLM completion
2. [Shell Step](#shell-step) - Command execution
3. [Tool Step](#tool-step) - External tools
4. [Gate Step](#gate-step) - Human approval
5. [Conditional Step](#conditional-step) - Conditional execution
6. [Loop Step](#loop-step) - Iteration

### Common Step Properties

All step types support:

```yaml
steps:
  step_name:
    # Identification
    name: "Human-readable name"  # Optional
    description: "Description"   # Optional
    
    # Dependencies
    needs: [previous_step]       # Dependencies
    
    # Execution control
    if: "condition"              # Conditional execution
    timeout: 60s                 # Timeout duration
    retry: 3                     # Retry attempts
    retry_delay: 5s              # Delay between retries
    
    # Error handling
    on_failure: abort            # abort | continue | ask
    on_timeout: abort            # abort | continue | ask
    
    # Always run (like finally)
    always: false
```

### AI Step

The most common step type - sends a prompt to an LLM.

```yaml
steps:
  analyze:
    model: claude-sonnet        # Required: which model
    context_needs: [git, files] # What context to include
    prompt: |                   # Required: the prompt
      Analyze this code for security issues.
      
      Focus on:
      - Authentication flaws
      - Injection vulnerabilities
    
    # Optional parameters
    temperature: 0.7
    max_tokens: 4000
    
    # Extract structured data from response
    extract:
      decisions: true
      concerns: true
      custom:
        estimated_effort: "Estimated hours"
        
    # Save outputs to variables
    output:
      full: $response            # Full response
      decisions: $decisions      # Extracted decisions
      concerns: $concerns        # Extracted concerns
```

#### AI Step Properties

| Property | Type | Required | Description |
|----------|------|----------|-------------|
| `model` | `string` | Yes | Model to use |
| `prompt` | `string` | Yes | Prompt template |
| `context_needs` | `string[]` | No | Context types to include |
| `temperature` | `number` | No | Sampling temperature |
| `max_tokens` | `number` | No | Maximum tokens |
| `extract` | `object` | No | Extraction configuration |
| `output` | `object` | No | Output variable mapping |

### Shell Step

Execute shell commands.

```yaml
steps:
  test:
    type: shell
    run: |
      go test ./...
      echo "Tests complete"
    workdir: ./src              # Working directory
    env:                        # Environment variables
      GOPROXY: "direct"
      CGO_ENABLED: "0"
    timeout: 5m
    retry: 2
    on_failure: continue        # Continue on failure
    
  cleanup:
    type: shell
    run: "rm -rf tmp/"
    always: true                # Run even if workflow fails
```

#### Shell Step Properties

| Property | Type | Required | Description |
|----------|------|----------|-------------|
| `run` | `string` | Yes | Command to execute |
| `workdir` | `string` | No | Working directory |
| `env` | `map` | No | Environment variables |
| `shell` | `string` | No | Shell to use (bash, sh, etc.) |

#### Capturing Output

```yaml
steps:
  version:
    type: shell
    run: cat package.json | jq -r .version
    output:
      version: stdout            # Capture stdout
      
  tests:
    type: shell
    run: go test -cover ./...
    output:
      coverage:
        pattern: "coverage: ([0-9.]+)%"  # Regex capture
        type: float
```

### Tool Step

Execute external tools like aider or claude-code.

```yaml
steps:
  implement:
    tool: aider
    context_needs: [decisions, concerns]
    prompt: |
      Implement the changes based on the analysis.
    options:
      auto_commit: true
      model: claude-sonnet
      
  review:
    tool: claude-code
    prompt: "Review these changes..."
    options:
      auto_edit: false
```

#### Built-in Tools

| Tool | Description | Options |
|------|-------------|---------|
| `aider` | AI pair programming | `auto_commit`, `model` |
| `claude-code` | Claude CLI | `auto_edit` |

#### Custom Tools

Define in `.hive/tools/*.yaml`:

```yaml
# .hive/tools/notify-slack.yaml
name: notify-slack
inputs:
  message:
    type: string
    required: true
  channel:
    type: string
    default: "#general"

run: |
  curl -X POST "${SLACK_WEBHOOK}" \
    -H "Content-Type: application/json" \
    -d '{"channel":"{{inputs.channel}}","text":"{{inputs.message}}"}'
```

Use in workflow:

```yaml
steps:
  notify:
    tool: notify-slack
    inputs:
      message: "Deployment complete!"
      channel: "#deployments"
```

### Gate Step

Pause for human approval.

```yaml
steps:
  approve:
    type: gate
    needs: [propose_changes]
    prompt: |
      ## Proposed Changes
      
      {{$changes_summary}}
      
      Proceed with implementation?
    options: [yes, no, modify]
    on_no: abort                  # Abort workflow
    on_modify:
      step: modify_changes        # Jump to different step
```

#### Gate Step Properties

| Property | Type | Required | Description |
|----------|------|----------|-------------|
| `prompt` | `string` | Yes | Prompt to display |
| `options` | `string[]` | No | Options: `[yes, no, modify]` |
| `on_no` | `string` | No | Action on "no": `abort` or `continue` |
| `on_modify` | `object` | No | Jump configuration |

### Conditional Step

Execute based on a condition.

```yaml
steps:
  # Conditional execution
  fix_critical:
    model: claude-sonnet
    if: "len(concerns.critical) > 0"
    context_needs: [concerns]
    prompt: "Fix these critical concerns..."
    
  # Conditional with else
  notify:
    model: gpt-4o-mini
    if: "len(concerns) > 0"
    prompt: "Summarize the concerns..."
    else:
      type: shell
      run: echo "No concerns found!"
```

#### Condition Syntax

Conditions use a simple expression language:

```yaml
# Variable existence
if: "$analysis"

# Comparisons
if: "inputs.priority == 'high'"
if: "inputs.count > 10"
if: "steps.analyze.duration > 60"

# Array operations
if: "len(concerns) > 0"
if: "len(concerns.critical) > 0"

# Boolean logic
if: "len(concerns) > 0 && inputs.priority == 'high'"
if: "concerns.critical || concerns.high"

# String matching
if: "contains(context.git.branch, 'feature/')"
```

### Loop Step

Iterate over arrays.

```yaml
steps:
  review_files:
    foreach: "{{$files_to_review}}"
    model: gpt-4o
    prompt: "Review file: {{item}}"
    parallel: true              # Run in parallel
    max_parallel: 3             # Limit concurrency
```

#### Loop Variables

| Variable | Description |
|----------|-------------|
| `{{item}}` | Current array element |
| `{{index}}` | Current index (0-based) |
| `{{first}}` | True if first element |
| `{{last}}` | True if last element |

#### Loop Example with Aggregation

```yaml
steps:
  review_each:
    foreach: "{{$files}}"
    model: gpt-4o-mini
    prompt: "Quick review of {{item}}"
    output:
      result: $results[{{index}}]
      
  aggregate:
    model: gpt-4o
    needs: [review_each]
    prompt: |
      Aggregate these reviews:
      {{#each $results}}
      File {{index}}: {{this}}
      {{/each}}
```

## Dependencies

By default, steps run sequentially. Use `needs` to create explicit dependencies.

### Sequential (Default)

```yaml
steps:
  analyze:     # Runs first
    model: claude-sonnet
    
  prioritize:  # Runs after analyze
    model: gpt-4o-mini
    
  report:      # Runs after prioritize
    model: ollama/llama3
```

### Parallel Execution

```yaml
steps:
  # These run in parallel
  lint:
    type: shell
    run: golangci-lint run
    
  test:
    type: shell
    run: go test ./...
    
  security:
    model: claude-sonnet
    prompt: "Security scan..."

  # This runs after all three complete
  report:
    needs: [lint, test, security]
    model: gpt-4o-mini
    prompt: "Summarize results..."
```

### Complex DAG

```yaml
# Execution order:
#
#   analyze ----> test ----> deploy
#                   ^
#   lint -----------|
#                   |
#   security --------

steps:
  analyze:
    model: claude-sonnet
    
  lint:
    type: shell
    run: golangci-lint run
    
  security:
    model: claude-sonnet
    
  test:
    needs: [analyze, lint]
    type: shell
    run: go test ./...
    
  deploy:
    needs: [test, security]
    type: shell
    run: ./deploy.sh
```

## Hooks

Define actions that run at workflow lifecycle events.

### Available Hooks

```yaml
hooks:
  on_start:
    - shell: echo "Starting {{workflow.name}}..."
    
  on_step_start:
    - log: "Starting step {{step.name}}"
    
  on_step_complete:
    - log: "Step {{step.name}} completed in {{step.duration}}"
    
  on_step_error:
    - model: ollama/llama3
      prompt: "Summarize this error: {{error}}"
      
  on_failure:
    - tool: notify-slack
      inputs:
        message: "Workflow {{workflow.name}} failed: {{error}}"
        
  on_success:
    - shell: echo "Workflow complete!"
    - tool: notify-slack
      inputs:
        message: "Workflow {{workflow.name}} completed"
        
  on_complete:  # Runs on success or failure
    - shell: rm -rf tmp/
```

### Hook Actions

| Action | Description |
|--------|-------------|
| `shell` | Run shell command |
| `log` | Log a message |
| `model` | Run AI prompt |
| `tool` | Execute tool |

## Templating

Workflow files support Handlebars-style templating.

### Variable Types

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
{{context.git.diff}}

# Step metadata
{{steps.analyze.duration}}
{{steps.analyze.cost}}
{{steps.analyze.tokens}}

# Workflow metadata
{{workflow.name}}
{{workflow.started_at}}
```

### Helpers

```yaml
# Conditionals
{{#if concerns}}
There are concerns!
{{/if}}

{{#unless concerns}}
No concerns found.
{{/unless}}

{{#if (eq inputs.priority "high")}}
High priority!
{{/if}}

# Loops
{{#each concerns}}
- [{{severity}}] {{what}}
{{/each}}

# With block
{{#with context.git}}
Branch: {{branch}}
Commit: {{commit}}
{{/with}}

# Comparison helpers
eq a b       # a == b
ne a b       # a != b
gt a b       # a > b
gte a b      # a >= b
lt a b       # a < b
lte a b      # a <= b

# String helpers
upper str    # Uppercase
lower str    # Lowercase
contains str substr  # Contains check
len array    # Array length
```

## Complete Example

```yaml
# .hive/workflows/security-review.yaml

name: security-review
description: "Comprehensive security review with two-AI verification"
version: 1

triggers:
  - "security review"
  - "check security"
  - pattern: "audit {{target}}"
    inputs:
      target:
        default: "."

inputs:
  target:
    type: string
    default: "."
    prompt: "What to review?"
  focus:
    type: enum
    values: [quick, thorough]
    default: thorough

context:
  needs: [git, files]
  git:
    include: ["*.go", "*.py", "*.js", "*.ts"]
    exclude: ["vendor/", "node_modules/"]
    max_diff_lines: 300
  files:
    include: ["**/auth/**", "**/security/**"]

steps:
  # Primary analysis
  analyze:
    model: claude-sonnet
    context_needs: [git, files]
    prompt: |
      Perform a security review of {{inputs.target}}.
      
      Focus level: {{inputs.focus}}
      
      Check for:
      1. Authentication/authorization flaws
      2. Injection vulnerabilities
      3. Sensitive data exposure
      4. Cryptographic issues
      
      For each issue found, provide:
      - Severity (critical/high/medium/low)
      - Location (file:line)
      - Description
      - Exploitation scenario
      - Recommended fix
    extract:
      decisions: true
      concerns: true
    output:
      analysis: $security_analysis

  # Verification with different model
  verify:
    model: gpt-4o
    needs: [analyze]
    context_needs: [git]  # Fresh look
    prompt: |
      Independent security review. Find issues that might have been missed.
      Focus on logic flaws and edge cases.
    extract:
      concerns: true
    output:
      verification: $verification

  # Gate for high-severity issues
  check_critical:
    type: gate
    needs: [analyze, verify]
    if: "len(concerns.critical) > 0"
    prompt: |
      Critical security issues found:
      {{#each concerns.critical}}
      - {{what}} ({{where}})
      {{/each}}
      
      Continue with report generation?
    options: [yes, no]
    on_no: abort

  # Generate report
  report:
    model: ollama/llama3
    needs: [check_critical]
    context_needs: [decisions, concerns]
    prompt: |
      Format this security report:
      
      ## Findings
      {{#each concerns}}
      ### {{severity}}: {{what}}
      Location: {{where}}
      Suggested fix: {{suggested}}
      {{/each}}
      
      ## Decisions
      {{#each decisions}}
      - {{what}}: {{why}}
      {{/each}}
    output:
      report: $final_report

hooks:
  on_start:
    - log: "Starting security review of {{inputs.target}}"
    
  on_success:
    - shell: echo "Review complete!"
    - tool: notify-slack
      inputs:
        message: "Security review complete for {{inputs.target}}"
```
