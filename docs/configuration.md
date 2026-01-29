# Configuration

Hive uses a hierarchical configuration system with user-level and project-level settings.

## Configuration Hierarchy

Settings are applied in the following priority (highest to lowest):

```
1. CLI flags           $ hive run deploy --model gpt-4o
2. Environment         $ HIVE_MODEL=gpt-4o hive run deploy
3. Project config      .hive/config.yaml (shared, git-tracked)
4. User config         ~/.hive/config.yaml (personal, secrets)
5. Defaults            Built into Hive
```

## User Configuration

The user configuration contains personal settings and secrets. **This should NOT be committed to git.**

### Location

- **macOS/Linux**: `~/.hive/config.yaml`
- **Windows**: `%USERPROFILE%\.hive\config.yaml`

### Example Configuration

```yaml
# ~/.hive/config.yaml

# Provider API keys
providers:
  anthropic:
    api_key: sk-ant-xxxxx
  openai:
    api_key: sk-xxxxx
  gemini:
    api_key: xxxxx
  azure:
    api_key: xxxxx
    base_url: https://your-resource.openai.azure.com
    api_version: 2024-02-15-preview

# Local Ollama models
ollama:
  base_url: http://localhost:11434
  models: [llama3, codellama, mistral, llama3.1]

# Personal defaults
defaults:
  model: claude-sonnet
  temperature: 0.7
  max_tokens: 4000

# Budget controls
budget:
  daily: 10.00
  monthly: 100.00
  alert_threshold: 0.8  # Alert at 80% of budget

# LiteLLM configuration
litellm:
  cache: true
  cache_ttl: 3600
  retry_attempts: 3
  retry_backoff: exponential
  timeout: 60s
```

### Provider Configuration

#### Anthropic

```yaml
providers:
  anthropic:
    api_key: sk-ant-xxxxx
    # Optional: specify default model
    default_model: claude-sonnet-4-20250514
```

#### OpenAI

```yaml
providers:
  openai:
    api_key: sk-xxxxx
    organization: org-xxxxx  # Optional
    default_model: gpt-4o
```

#### Ollama (Local Models)

```yaml
ollama:
  base_url: http://localhost:11434
  models:
    - llama3
    - codellama
    - mistral
```

#### Multiple Providers (Fallback)

```yaml
providers:
  anthropic:
    api_key: sk-ant-xxxxx
    priority: 1
  openai:
    api_key: sk-xxxxx
    priority: 2
  ollama:
    base_url: http://localhost:11434
    priority: 3
```

## Project Configuration

The project configuration contains settings specific to a project. **This should be committed to git.**

### Location

`.hive/config.yaml` (in your project root)

### Example Configuration

```yaml
# .hive/config.yaml

project:
  name: my-awesome-app
  description: Backend API service
  
# Project-specific defaults
defaults:
  model: gpt-4o  # This project prefers OpenAI

# Context collection settings
context:
  git:
    enabled: true
    include: ["*.go", "*.yaml", "*.sql", "*.md"]
    exclude: ["vendor/", "node_modules/", "*.test.go"]
    max_diff_lines: 500
    include_history: 5  # Recent commits for context
    
  files:
    include: ["README.md", "docs/", "api/"]
    exclude: ["*.log", "tmp/"]
    max_file_size: 50kb
    
  env:
    load: [".env.example"]  # Load for reference (not secrets)
    expose: [DATABASE_URL, API_VERSION]

# Model routing rules
routing:
  rules:
    # Security reviews always use Claude
    - match:
        step_name: ["*security*", "*auth*", "*vulnerability*"]
      model: claude-sonnet
      reason: "Security-critical analysis"
      
    # Simple formatting uses local model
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
    budget:
      max_per_run: 5.00
```

### Context Configuration

#### Git Context

```yaml
context:
  git:
    enabled: true                    # Enable git context collection
    include: ["*.go", "*.js"]        # File patterns to include in diff
    exclude: ["vendor/", "*_test.go"] # File patterns to exclude
    max_diff_lines: 500              # Limit diff size
    max_file_size: 100kb             # Skip files larger than this
    include_history: 5               # Include N recent commit messages
    include_untracked: false         # Include untracked files
```

#### File Context

```yaml
context:
  files:
    include: ["README.md", "docs/"]  # Files/directories to include
    exclude: ["*.tmp", "cache/"]     # Patterns to exclude
    max_file_size: 50kb              # Skip files larger than this
    max_total_size: 500kb            # Total size limit for all files
```

#### Environment Context

```yaml
context:
  env:
    load: [".env.example"]           # Load these files for reference
    expose: [API_VERSION, NODE_ENV]   # Expose these env vars to workflows
    mask: [PASSWORD, SECRET, TOKEN]   # Mask these in logs
```

### Model Routing

Routing rules allow automatic model selection based on step characteristics:

```yaml
routing:
  # Default model for this project
  default: gpt-4o
  
  # Routing rules (evaluated in order)
  rules:
    # Rule 1: Security steps use Claude
    - match:
        step_name: ["*security*", "*vuln*"]
      model: claude-sonnet
      temperature: 0.3
      
    # Rule 2: Code generation uses Claude
    - match:
        step_type: generate
        step_name: ["*code*", "*implement*"]
      model: claude-sonnet
      
    # Rule 3: Summarization uses cheap model
    - match:
        step_type: summarize
      model: gpt-4o-mini
      
    # Rule 4: Trivial tasks use local model
    - match:
        step_name: ["*format*", "*lint*"]
      model: ollama/llama3
      
    # Rule 5: Implementation uses aider
    - match:
        step_type: implement
        has_git: true
      tool: aider
      options:
        auto_commit: false
```

Match criteria:

| Field | Type | Description |
|-------|------|-------------|
| `step_name` | `string[]` | Glob patterns matching step name |
| `step_type` | `string` | Step type (ai, shell, tool, etc.) |
| `workflow` | `string` | Workflow name |
| `has_git` | `bool` | Whether repo has git |

### Natural Language Triggers

Define phrases that trigger workflows:

```yaml
triggers:
  # Simple trigger
  deploy:
    phrases: ["deploy", "ship it", "push to prod"]
    workflow: deploy
    
  # Trigger with variable extraction
  review:
    phrases:
      - "review {{target}}"
      - "check {{target}} for issues"
    workflow: review
    inputs:
      target:
        pattern: "(\\S+)"  # Extract first word
        
  # Trigger with confirmation
  production-deploy:
    phrases: ["deploy to production", "prod deploy"]
    workflow: deploy
    inputs:
      environment:
        value: production
    confirm: "This will deploy to production. Continue?"
```

## LiteLLM Configuration

LiteLLM handles provider abstraction. Create `~/.hive/litellm.yaml`:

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

# Fallback chains
fallbacks:
  - claude-sonnet: [gpt-4o, ollama/llama3]
  - gpt-4o: [claude-sonnet]
  - gpt-4o-mini: [ollama/llama3]

# Caching
litellm_settings:
  cache: true
  cache_params:
    type: disk
    disk_cache_dir: ~/.hive/cache/litellm
  
  # Budget
  max_budget: 10.0
  budget_duration: 24h
```

## Environment Variables

You can use environment variables in any configuration:

```yaml
# Reference env vars with ${VAR} or $VAR
providers:
  anthropic:
    api_key: ${ANTHROPIC_API_KEY}
    
defaults:
  model: ${HIVE_DEFAULT_MODEL:-claude-sonnet}  # With default
```

## Configuration Commands

```bash
# View effective configuration
$ hive config

# Set a configuration value
$ hive config set default.model gpt-4o

# Get a configuration value
$ hive config get default.model

# Show provider status
$ hive config providers

# Initialize user config
$ hive config init

# Validate configuration
$ hive config validate
```

## Best Practices

### Secrets Management

**DO:**
- Store API keys in `~/.hive/config.yaml` (user config)
- Use environment variables for CI/CD
- Use a secrets manager reference (e.g., `api_key: ${VAULT_ANTHROPIC_KEY}`)

**DON'T:**
- Commit API keys to git
- Put secrets in project config
- Log API keys in workflow outputs

### Project-Specific Settings

**Good for project config:**
- File include/exclude patterns
- Routing rules
- Workflow triggers
- Environment-specific settings

**Good for user config:**
- API keys
- Personal preferences (temperature, etc.)
- Budget limits
- Local model settings

### Team Sharing

Share project configurations by committing `.hive/config.yaml`:

```yaml
# .hive/config.yaml - commit this

project:
  name: shared-project

context:
  git:
    include: ["*.go"]
    exclude: ["vendor/"]
    
routing:
  rules:
    - match:
        step_name: ["*security*"]
      model: claude-sonnet
```

Individual developers override in their user config:

```yaml
# ~/.hive/config.yaml - don't commit this

defaults:
  model: gpt-4o  # Personal preference

providers:
  anthropic:
    api_key: sk-ant-xxxxx  # Personal key
```

## Complete Example

```yaml
# ~/.hive/config.yaml
providers:
  anthropic:
    api_key: ${ANTHROPIC_API_KEY}
  openai:
    api_key: ${OPENAI_API_KEY}

defaults:
  model: claude-sonnet
  temperature: 0.7

budget:
  daily: 15.00
```

```yaml
# .hive/config.yaml
project:
  name: api-service
  description: REST API backend

defaults:
  model: gpt-4o

context:
  git:
    enabled: true
    include: ["*.go", "*.proto"]
    exclude: ["vendor/", "*_test.go", "mocks/"]
    max_diff_lines: 300
  files:
    include: ["README.md", "API.md"]
    max_file_size: 30kb

routing:
  rules:
    - match:
        step_name: ["*security*", "*auth*"]
      model: claude-sonnet
    - match:
        step_type: summarize
      model: gpt-4o-mini

triggers:
  deploy:
    phrases: ["deploy", "ship it"]
    workflow: deploy
```
