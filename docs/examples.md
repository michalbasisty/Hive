# Examples

This guide provides example workflows for common use cases.

## Table of Contents

1. [Security Review](#security-review)
2. [Code Review](#code-review)
3. [Feature Implementation](#feature-implementation)
4. [Testing](#testing)
5. [Deployment](#deployment)
6. [Debugging](#debugging)
7. [Documentation](#documentation)

---

## Security Review

A comprehensive security review using two AIs for verification.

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
    prompt: "What to review?"

context:
  needs: [git, files]
  git:
    include: ["*.go", "*.py", "*.js", "*.ts"]
    exclude: ["vendor/", "node_modules/"]
    max_diff_lines: 300
  files:
    include: ["**/auth/**", "**/security/**", "**/*secret*"]

steps:
  # Primary analysis with Claude (best at security)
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
      6. Race conditions
      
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
    context_needs: [git]  # Fresh look, don't bias with Claude's analysis
    prompt: |
      Independent security review. Find issues Claude might have missed.
      
      Focus on:
      - Logic flaws
      - Race conditions
      - Edge cases in auth
      
      Check the same code but with a different perspective.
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
      
      Create a final prioritized list.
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

**Usage:**
```bash
$ hive run security-review
$ hive run security-review --target ./src/auth
```

---

## Code Review

General code review with quality checks.

```yaml
# .hive/workflows/review.yaml

name: review
description: "Comprehensive code review"

triggers:
  - "review"
  - "review my code"
  - "check {{target}}"

inputs:
  target:
    type: string
    default: "."
    prompt: "What to review?"
  focus:
    type: enum
    values: [security, performance, all]
    default: all

context:
  needs: [git, files]
  git:
    include: ["*.go", "*.py", "*.js", "*.ts"]

steps:
  analyze:
    model: claude-sonnet
    context_needs: [git, files]
    prompt: |
      Review this code. Focus: {{inputs.focus}}
      
      Check for:
      {{#if (eq inputs.focus "security")}}
      - Authentication/authorization flaws
      - Injection vulnerabilities
      - Data exposure risks
      {{else if (eq inputs.focus "performance")}}
      - N+1 queries
      - Memory leaks
      - Inefficient algorithms
      {{else}}
      - Code quality issues
      - Security concerns
      - Performance problems
      - Best practices
      {{/if}}
      
      Be specific and actionable.
    extract:
      decisions: true
      concerns: true
    output:
      analysis: $analysis

  prioritize:
    model: gpt-4o-mini  # Cheap model for simple task
    needs: [analyze]
    context_needs: [concerns]  # Only needs concerns
    prompt: |
      Prioritize these concerns by impact and effort.
      Return ordered list with quick wins first.
    output:
      priorities: $priorities

  summarize:
    model: ollama/llama3  # Free, just formatting
    needs: [prioritize]
    context_needs: [decisions, concerns]
    prompt: |
      Create a brief summary suitable for PR comment.
      Include top 3 concerns and recommended actions.
```

---

## Feature Implementation

AI-assisted feature implementation with review.

```yaml
# .hive/workflows/implement.yaml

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

**Usage:**
```bash
$ hive run implement --feature "user authentication"
$ hive run implement --feature "rate limiting" --approach production
```

---

## Testing

Automated test generation and execution.

```yaml
# .hive/workflows/test.yaml

name: test
description: "Generate and run tests"

triggers:
  - "test"
  - "run tests"
  - "test {{target}}"

inputs:
  target:
    type: string
    default: "."
  coverage:
    type: bool
    default: true

context:
  needs: [git, files]
  git:
    include: ["*.go"]
    exclude: ["*_test.go"]

steps:
  # Analyze what needs testing
  analyze:
    model: claude-sonnet
    context_needs: [git, files]
    prompt: |
      Analyze this code and identify:
      1. Functions that lack tests
      2. Edge cases not covered
      3. Critical paths needing more coverage
    extract:
      decisions: true
    output:
      analysis: $analysis

  # Generate tests
  generate:
    model: claude-sonnet
    needs: [analyze]
    context_needs: [decisions]
    prompt: |
      Generate tests for the identified gaps.
      
      Focus on:
      {{#each decisions}}
      - {{this.what}}
      {{/each}}
      
      Follow table-driven test patterns.
    output:
      tests: $new_tests

  # Apply tests with aider
  apply:
    tool: aider
    needs: [generate]
    prompt: |
      Add these tests to the codebase:
      {{$new_tests}}

  # Run tests
  run:
    type: shell
    needs: [apply]
    run: |
      {{#if inputs.coverage}}
      go test -cover -race ./...
      {{else}}
      go test ./...
      {{/if}}
    on_failure: ask

  # Coverage report
  coverage:
    type: shell
    needs: [run]
    run: go test -coverprofile=coverage.out ./... && go tool cover -func=coverage.out
    output:
      report: stdout
```

---

## Deployment

Safe deployment with verification.

```yaml
# .hive/workflows/deploy.yaml

name: deploy
description: "Deploy with safety checks"

triggers:
  - "deploy"
  - "ship it"
  - "push to {{environment}}"

inputs:
  environment:
    type: enum
    values: [staging, production]
    default: staging
    prompt: "Deploy to which environment?"
  skip_tests:
    type: bool
    default: false

context:
  needs: [git]
  git:
    include: ["*.go", "*.yaml"]

steps:
  # Pre-deployment checks
  preflight:
    type: shell
    run: |
      echo "Checking prerequisites..."
      git diff --quiet || { echo "Uncommitted changes!"; exit 1; }
      echo "All checks passed"

  # Run tests (unless skipped)
  test:
    type: shell
    if: "!inputs.skip_tests"
    needs: [preflight]
    run: go test -race ./...
    timeout: 10m

  # Security scan
  security:
    model: claude-sonnet
    needs: [preflight]
    context_needs: [git]
    prompt: |
      Quick security scan of changes.
      Any critical issues that should block deployment?
    extract:
      concerns: true

  # Gate for production
  approve:
    type: gate
    needs: [test, security]
    if: "inputs.environment == 'production'"
    prompt: |
      Deploy to **PRODUCTION**?
      
      Environment: {{inputs.environment}}
      Commit: {{context.git.commit}}
      
      {{#if concerns}}
      ⚠️ Security concerns found:
      {{#each concerns}}
      - [{{severity}}] {{what}}
      {{/each}}
      {{/if}}
    options: [yes, no]
    on_no: abort

  # Deploy
  deploy:
    type: shell
    needs: [approve]
    run: |
      echo "Deploying to {{inputs.environment}}..."
      ./scripts/deploy.sh {{inputs.environment}}
    timeout: 15m

  # Verify deployment
  verify:
    type: shell
    needs: [deploy]
    run: |
      sleep 5
      curl -sf https://{{inputs.environment}}.api.example.com/health || exit 1
      echo "Deployment verified!"
    retry: 3
    retry_delay: 10s

  # Notify
  notify:
    tool: notify-slack
    needs: [verify]
    inputs:
      channel: "#deployments"
      message: "Deployed to {{inputs.environment}}"
```

---

## Debugging

AI-assisted debugging workflow.

```yaml
# .hive/workflows/debug.yaml

name: debug
description: "AI-assisted debugging"

triggers:
  - "debug"
  - "fix {{issue}}"
  - "why is {{issue}} happening"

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
  files:
    include: ["**/*.go", "**/*.log"]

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

**Usage:**
```bash
$ hive run debug --issue "users can't login"
$ hive run debug --issue "high memory usage"
```

---

## Documentation

Generate and update documentation.

```yaml
# .hive/workflows/docs.yaml

name: docs
description: "Generate and update documentation"

triggers:
  - "update docs"
  - "document {{target}}"

inputs:
  target:
    type: string
    default: "."

context:
  needs: [git, files]
  files:
    include: ["**/*.go", "README.md"]

steps:
  # Analyze code changes
  analyze:
    model: gpt-4o
    context_needs: [git, files]
    prompt: |
      Analyze the code changes and identify documentation needs:
      1. New functions/types needing documentation
      2. README updates needed
      3. API documentation updates
    output:
      analysis: $analysis

  # Generate API docs
  api_docs:
    model: claude-sonnet
    needs: [analyze]
    context_needs: [changes]
    prompt: |
      Generate Go doc comments for new/changed functions:
      {{#each changes}}
      File: {{this.path}}
      {{/each}}
    output:
      docs: $api_docs

  # Update README
  readme:
    model: gpt-4o
    needs: [analyze]
    context_needs: [changes, decisions]
    prompt: |
      Update README.md with any API changes or new features.
      Keep existing structure. Update relevant sections only.
    output:
      readme: $readme_update

  # Apply documentation
  apply_docs:
    tool: aider
    needs: [api_docs, readme]
    prompt: |
      Apply these documentation updates:
      
      API Documentation:
      {{$api_docs}}
      
      README Updates:
      {{$readme_update}}

  # Verify
  verify:
    type: shell
    needs: [apply_docs]
    run: |
      # Check that code compiles
      go build ./...
      # Check documentation
      go doc ./...
```

---

## Tips for Writing Workflows

### 1. Start Simple

Begin with a minimal workflow and add complexity as needed:

```yaml
# Start with this
steps:
  analyze:
    model: claude-sonnet
    prompt: "Review this code"

# Then add extraction
steps:
  analyze:
    model: claude-sonnet
    prompt: "Review this code"
    extract:
      concerns: true

# Then add more steps
steps:
  analyze:
    model: claude-sonnet
    prompt: "Review this code"
    extract:
      concerns: true
      
  summarize:
    model: gpt-4o-mini
    needs: [analyze]
    prompt: "Summarize these concerns"
```

### 2. Use Appropriate Models

- **Claude Opus**: Complex reasoning, architecture decisions
- **Claude Sonnet**: General tasks, security reviews
- **GPT-4o**: Fast, good for verification
- **GPT-4o-mini**: Simple tasks, formatting
- **Ollama models**: Free tasks, summarization

### 3. Extract Structured Data

Always extract decisions and concerns:

```yaml
extract:
  decisions: true  # Capture "what was decided"
  concerns: true   # Capture "what are the issues"
```

### 4. Use Gates for Important Decisions

```yaml
approve_deployment:
  type: gate
  needs: [test, security]
  prompt: "Deploy to production?"
  options: [yes, no]
  on_no: abort
```

### 5. Add Timeouts

```yaml
steps:
  long_running:
    model: claude-sonnet
    prompt: "Complex analysis..."
    timeout: 10m  # Don't wait forever
```

### 6. Handle Failures Gracefully

```yaml
steps:
  test:
    type: shell
    run: go test ./...
    on_failure: ask  # Ask user what to do
    
  optional_check:
    type: shell
    run: ./optional-script.sh
    on_failure: continue  # Don't fail workflow
```
