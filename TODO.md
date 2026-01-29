# Hive Development Todo

## Phase 1: Foundation (Weeks 1-2)
**Goal:** Run a 2-step workflow with Claude.

### Project Setup
- [ ] Initialize Go module (`go mod init github.com/hive`)
- [ ] Set up project directory structure (`cmd/`, `internal/`, `pkg/`)
- [ ] Initialize Cobra CLI skeleton
  - [ ] `hive` root command
  - [ ] `hive version` command
  - [ ] `hive init` command stub
  - [ ] `hive run` command stub

### Configuration System
- [ ] Define configuration structs (UserConfig, ProjectConfig)
- [ ] Implement Viper for config loading
- [ ] Implement config hierarchy logic (CLI flags > Env > Project > User > Defaults)
- [ ] Create default configuration generator for `hive init`
- [ ] Add YAML validation for config files

### LiteLLM Integration
- [ ] Design Go wrapper for LiteLLM
- [ ] Implement Python subprocess client (`cmd/litellm-client`)
- [ ] Create `Complete` function with support for:
  - [ ] Model selection
  - [ ] Messages list
  - [ ] Temperature/MaxTokens parameters
- [ ] Implement basic error handling and parsing of JSON response
- [ ] Test connection with a local Ollama instance (smoke test)

### Workflow Parsing
- [ ] Define `Workflow`, `Step`, `Trigger` structs matches YAML spec
- [ ] Implement YAML parser for `.hive/workflows/*.yaml`
- [ ] Add basic validation (required fields, valid step types)
- [ ] Create `WorkflowLoader` to find and parse all workflows in a project

### Simple Executor
- [ ] Create `Executor` struct
- [ ] Implement sequential step execution logic
- [ ] Implement variable substitution (basic `{{input}}` replacement)
- [ ] Connect `Executor` to `LiteLLMClient`
- [ ] **Milestone:** Execute a hardcoded 2-step workflow (Prompt -> Output -> Prompt -> Output)

---

## Phase 2: Context Engine (Weeks 3-4)
**Goal:** Context flows between steps correctly.

### Context Collection
- [ ] **Git Collector**
  - [ ] Implement `git diff` wrapper
  - [ ] Implement `git status` wrapper
  - [ ] Add file filtering (include/exclude patterns)
- [ ] **File Collector**
  - [ ] Implement glob matching for file inclusion
  - [ ] Add size limit checks
  - [ ] Read file contents into memory map
- [ ] **Env Collector**
  - [ ] Load specific env vars defined in config

### Context Storage & Variables
- [ ] Define `WorkflowContext` data structure
- [ ] Implement variable store (`$var_name`)
- [ ] Implement template interpolation engine (using `text/template` or similar)
- [ ] Allow steps to access previous step outputs via variables

### Context Extraction
- [ ] Design extraction prompt templates
- [ ] Implement `ContextExtractor` service
- [ ] Parse JSON output from LLM for:
  - [ ] `decisions`
  - [ ] `concerns`
  - [ ] `changes`
- [ ] Update `WorkflowContext` with extracted data

### Context Injection
- [ ] Implement `PromptBuilder`
- [ ] Logic to filter context based on `context_needs`
- [ ] Format context sections (Decisions, Concerns, Git Diff) for prompt injection
- [ ] **Milestone:** Run "Analyze -> Plan" workflow where Plan references Analysis decisions

---

## Phase 3: Workflow Features (Weeks 5-6)
**Goal:** Complex workflows with branches and tools.

### DAG Scheduler
- [ ] Implement dependency graph resolution for steps
- [ ] Add detection for circular dependencies
- [ ] Implement parallel execution for independent steps (goroutines)
- [ ] Add wait/synchronization logic

### Control Flow
- [ ] **Gates:** Implement `type: gate` (CLI prompt for user input)
- [ ] **Conditionals:** Implement `if` field evaluation (expression parsing)
- [ ] **Loops:** Implement `foreach` iteration logic
- [ ] **Error Handling:** Implement `retry` counts and `on_failure` strategies

### Tool System
- [ ] Define `Tool` interface
- [ ] Implement Built-in Tools:
  - [ ] `read_file`
  - [ ] `write_file`
  - [ ] `shell`
  - [ ] `git_diff`
- [ ] Implement Project Tools (load from `.hive/tools/*.yaml`)
- [ ] Create tool execution sandbox/safety checks

---

## Phase 4: Interface (Weeks 7-8)
**Goal:** Polished interactive experience.

### TUI (Bubble Tea)
- [ ] Design main TUI layout
- [ ] Implement real-time progress view (step spinners, status bars)
- [ ] Implement interactive inputs (for Gates and `hive init`)
- [ ] Add syntax highlighting for code/markdown outputs

### History & Persistence
- [ ] Design SQLite or JSON-based run storage
- [ ] Implement `hive history` command
- [ ] Implement run logging (inputs, outputs, context snapshots)
- [ ] Add `hive replay` capability

### Cost Tracking
- [ ] Hook into LiteLLM usage stats
- [ ] Implement cost aggregation (per run, per session)
- [ ] Add budget alert logic
- [ ] Create `hive cost` command

---

## Phase 5: Polish (Weeks 9-10)
**Goal:** v0.1.0 Release.

### Documentation & Templates
- [ ] Write comprehensive user guide (move `docs/` content to website/wiki if needed)
- [ ] Create standard workflow templates (`deploy`, `review`, `refactor`)
- [ ] Update `hive init` to use templates

### CLI Adapters
- [ ] Implement `aider` adapter (executing Aider as a subprocess tool)
- [ ] Implement `claude-code` adapter

### Testing & CI
- [ ] Add unit tests for core packages (Context, Executor, Parser)
- [ ] Create integration tests with mocked LLM responses
- [ ] Set up GitHub Actions for build and test

### Release
- [ ] Create release build script (cross-compilation)
- [ ] Set up Homebrew tap
- [ ] Finalize README and marketing materials

---

## Backlog / Future
- [ ] MCP (Model Context Protocol) Bridge
- [ ] Web UI for monitoring workflows
- [ ] Remote execution (server mode)
- [ ] Plugin system for custom collectors
