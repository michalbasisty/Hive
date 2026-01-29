# Hive Documentation

**Context-Preserving AI Workflow Orchestrator**

*Eliminate the copy-paste. Keep the control.*

---

## What is Hive?

Hive is a workflow engine designed to preserve context across AI interactions. Instead of manually copying and pasting outputs between different AI tools (Claude, GPT, aider, etc.), Hive automates the flow while maintaining structured context at every step.

## The Problem

Traditional AI workflows look like this:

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

## The Solution

Hive preserves context across AI interactions:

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

## Core Principle: Context is Everything

### What Most Orchestrators Do (Wrong)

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

## When to Use Hive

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

## Quick Start

```bash
# Install Hive
$ go install github.com/hive/hive@latest

# Initialize project
$ hive init

# Run your first workflow
$ hive run review
```

See [Getting Started](./getting-started) for detailed installation and setup instructions.

## Documentation Structure

- **[Getting Started](./getting-started)** - Installation, setup, and first workflow
- **[Configuration](./configuration)** - User and project configuration
- **[Context Engine](./context-engine)** - How context flows between steps
- **[Workflow Syntax](./workflow-syntax)** - Complete workflow definition reference
- **[CLI Reference](./cli-reference)** - All commands and options
- **[Examples](./examples)** - Example workflows for common tasks
- **[Architecture](./architecture)** - System design and internals

## Project Structure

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
```

See [Configuration](./configuration) for details on the config hierarchy.

## Contributing

We welcome contributions! Please see our [Contributing Guide](https://github.com/hive/hive/blob/main/CONTRIBUTING.md) for details.

## License

Hive is released under the MIT License. See [LICENSE](https://github.com/hive/hive/blob/main/LICENSE) for details.
