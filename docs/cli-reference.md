# CLI Reference

Complete reference for the `hive` command-line interface.

## Global Flags

These flags work with any command:

| Flag | Description |
|------|-------------|
| `--config PATH` | Path to config file |
| `--project PATH` | Path to project directory |
| `-v, --verbose` | Enable verbose output |
| `-q, --quiet` | Suppress non-error output |
| `--no-color` | Disable colored output |
| `-h, --help` | Show help |
| `--version` | Show version |

## Commands

### hive

Launch the interactive shell.

```bash
$ hive

┌─────────────────────────────────────────────────────────────────┐
│  Hive v0.1.0                                                    │
│                                                                 │
│  Project: my-project (Go)                                      │
│  Workflows: deploy, review, test                               │
│  Providers: claude ✓, openai ✓, ollama ✓                       │
│                                                                 │
├─────────────────────────────────────────────────────────────────┤
│                                                                 │
│  You: review my code                                            │
│  ...                                                            │
```

**Aliases:** `hive shell`, `hive interactive`

---

### hive init

Initialize a new Hive project.

```bash
# Initialize in current directory
$ hive init

# Initialize in specific directory
$ hive init ./my-project

# Use a template
$ hive init --template go-api
$ hive init --template python-ml

# List available templates
$ hive init --list-templates
```

**Flags:**

| Flag | Description |
|------|-------------|
| `--template NAME` | Use a starter template |
| `--list-templates` | List available templates |
| `--force` | Overwrite existing configuration |
| `--minimal` | Create minimal config only |

---

### hive run

Run a workflow.

```bash
# Run by name
$ hive run review

# Run with inputs
$ hive run deploy --environment production
$ hive run review --target ./src/auth --focus security

# Run in dry-run mode
$ hive run deploy --dry-run

# Override model
$ hive run review --model gpt-4o

# Set timeout
$ hive run deploy --timeout 10m
```

**Flags:**

| Flag | Description |
|------|-------------|
| `--model MODEL` | Override model |
| `--temperature FLOAT` | Override temperature |
| `--dry-run` | Show what would be executed |
| `--timeout DURATION` | Workflow timeout |
| `--input KEY=VALUE` | Set input variable |
| `-i, --interactive` | Prompt for inputs |
| `--no-cache` | Disable response caching |
| `--parallel` | Allow parallel execution |
| `--sequential` | Force sequential execution |

---

### hive workflows

Manage workflows.

```bash
# List all workflows
$ hive workflows

# Show workflow details
$ hive workflows show review

# Create new workflow
$ hive workflows new
$ hive workflows new --name my-workflow

# Edit workflow
$ hive workflows edit review

# Validate workflow
$ hive workflows validate review

# Validate all workflows
$ hive workflows validate --all

# Copy workflow
$ hive workflows copy review security-review

# Delete workflow
$ hive workflows delete old-workflow
```

**Subcommands:**

| Command | Description |
|---------|-------------|
| `list` | List workflows (default) |
| `show NAME` | Show workflow details |
| `new` | Create new workflow |
| `edit NAME` | Edit workflow in $EDITOR |
| `validate NAME` | Validate workflow syntax |
| `copy SRC DST` | Copy workflow |
| `delete NAME` | Delete workflow |

---

### hive context

Inspect context that would be collected.

```bash
# Show all context
$ hive context

# Show specific context
$ hive context git
$ hive context files
$ hive context env

# Show context for specific workflow
$ hive context --workflow review

# Preview prompt for a step
$ hive context --workflow review --step analyze

# Output as JSON
$ hive context --json

# Save to file
$ hive context --output context.json
```

**Flags:**

| Flag | Description |
|------|-------------|
| `--workflow NAME` | Workflow to preview |
| `--step NAME` | Step to preview |
| `--target PATH` | Target path for context |
| `--json` | Output as JSON |
| `--output PATH` | Save to file |

---

### hive history

View workflow run history.

```bash
# Show recent runs
$ hive history

# Show runs of specific workflow
$ hive history review

# Show today's runs
$ hive history --today

# Show last N runs
$ hive history --last 10

# Show runs from date range
$ hive history --since 2024-01-01 --until 2024-01-31

# Show specific run
$ hive show run-abc123

# Replay a run
$ hive replay run-abc123

# Delete run history
$ hive history --clear
```

**Subcommands:**

| Command | Description |
|---------|-------------|
| `show ID` | Show run details |
| `replay ID` | Re-run with same inputs |
| `logs ID` | Show logs for run |
| `export ID` | Export run data |

---

### hive cost

Track and analyze costs.

```bash
# Show today's costs
$ hive cost

# Show this week
$ hive cost --week

# Show this month
$ hive cost --month

# Show specific date range
$ hive cost --since 2024-01-01 --until 2024-01-31

# Breakdown by workflow
$ hive cost --by-workflow

# Breakdown by model
$ hive cost --by-model

# Breakdown by step
$ hive cost --by-step

# Export cost data
$ hive cost --export costs.csv --format csv
```

**Flags:**

| Flag | Description |
|------|-------------|
| `--today` | Today's costs |
| `--week` | This week's costs |
| `--month` | This month's costs |
| `--since DATE` | Start date |
| `--until DATE` | End date |
| `--by-workflow` | Group by workflow |
| `--by-model` | Group by model |
| `--by-step` | Group by step |
| `--export PATH` | Export to file |
| `--format` | Export format (json, csv) |

---

### hive config

Manage configuration.

```bash
# Show effective configuration
$ hive config

# Show specific section
$ hive config providers
$ hive config defaults
$ hive config context

# Set configuration value
$ hive config set default.model gpt-4o
$ hive config set budget.daily 20.00

# Get configuration value
$ hive config get default.model

# Check provider status
$ hive config providers

# Test provider connection
$ hive config providers test anthropic

# Initialize user config
$ hive config init

# Validate configuration
$ hive config validate

# Show config file location
$ hive config --location

# Edit config in $EDITOR
$ hive config edit
```

**Subcommands:**

| Command | Description |
|---------|-------------|
| `set KEY VALUE` | Set configuration value |
| `get KEY` | Get configuration value |
| `providers` | Show provider status |
| `init` | Initialize configuration |
| `validate` | Validate configuration |
| `edit` | Edit configuration |

---

### hive tools

Manage tools.

```bash
# List available tools
$ hive tools

# Show tool details
$ hive tools show notify-slack

# Create new tool
$ hive tools new

# Validate tool
$ hive tools validate notify-slack

# Test tool
$ hive tools test notify-slack --input message="Test"
```

---

### hive cache

Manage the response cache.

```bash
# Show cache statistics
$ hive cache stats

# Clear cache
$ hive cache clear

# Clear specific model cache
$ hive cache clear --model claude-sonnet

# Show cache entries
$ hive cache list

# Remove specific entry
$ hive cache remove HASH
```

---

### hive status

Show system status.

```bash
$ hive status

┌─────────────────────────────────────────────────────────────┐
│ Hive Status                                                  │
├─────────────────────────────────────────────────────────────┤
│ Version: v0.1.0                                             │
│ Config: ~/.hive/config.yaml                                 │
│ Project: .hive/config.yaml                                  │
│                                                              │
│ Providers:                                                   │
│   ✓ anthropic (claude-sonnet, claude-opus)                  │
│   ✓ openai (gpt-4o, gpt-4o-mini)                            │
│   ✓ ollama (llama3, codellama)                              │
│                                                              │
│ Workflows: 5                                                 │
│   deploy, review, test, security-review, implement          │
│                                                              │
│ Today's Costs: $2.34 / $10.00                               │
│ Cache: 123 entries, 45 MB                                   │
└─────────────────────────────────────────────────────────────┘
```

---

### hive completion

Generate shell completion scripts.

```bash
# Bash
$ hive completion bash > /etc/bash_completion.d/hive

# Zsh
$ hive completion zsh > "${fpath[1]}/_hive"

# Fish
$ hive completion fish > ~/.config/fish/completions/hive.fish

# PowerShell
$ hive completion powershell > hive.ps1
```

---

## Environment Variables

| Variable | Description |
|----------|-------------|
| `HIVE_CONFIG` | Path to user config |
| `HIVE_PROJECT` | Path to project directory |
| `HIVE_HOME` | Hive home directory (default: `~/.hive`) |
| `HIVE_MODEL` | Default model |
| `HIVE_TEMPERATURE` | Default temperature |
| `HIVE_VERBOSE` | Enable verbose mode |
| `HIVE_NO_COLOR` | Disable colors |
| `EDITOR` | Editor for `edit` commands |

## Exit Codes

| Code | Meaning |
|------|---------|
| `0` | Success |
| `1` | General error |
| `2` | Invalid arguments |
| `3` | Configuration error |
| `4` | Workflow not found |
| `5` | Workflow execution failed |
| `6` | Step execution failed |
| `7` | User aborted |
| `8` | Timeout |
| `9` | Budget exceeded |
| `10` | Provider error |

## Examples

### Daily Development Workflow

```bash
# Start interactive shell
$ hive

# Review code before commit
$ hive run review --target ./src

# Run tests
$ hive run test

# Deploy to staging
$ hive run deploy --environment staging

# Check costs for today
$ hive cost --today
```

### CI/CD Integration

```bash
# In CI pipeline
$ hive run security-review --target ./src
$ hive run test --no-cache
$ hive run deploy --environment production --timeout 30m

# Export cost report
$ hive cost --export costs.json --format json
```

### Debugging

```bash
# Dry run to see what would happen
$ hive run deploy --dry-run

# Check context for a workflow
$ hive context --workflow review

# Preview prompt for a step
$ hive context --workflow review --step analyze

# Show detailed logs
$ hive history show run-abc123 --verbose

# Replay with debugging
$ hive replay run-abc123 --verbose
```
