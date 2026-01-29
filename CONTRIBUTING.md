# Contributing to Hive

Thank you for your interest in contributing to Hive! This document provides guidelines and instructions for contributing.

## Table of Contents

- [Code of Conduct](#code-of-conduct)
- [Getting Started](#getting-started)
- [Development Setup](#development-setup)
- [Project Structure](#project-structure)
- [Making Changes](#making-changes)
- [Testing](#testing)
- [Submitting Changes](#submitting-changes)
- [Coding Standards](#coding-standards)
- [Documentation](#documentation)

---

## Code of Conduct

We are committed to providing a welcoming and inclusive environment. Please be respectful and constructive in all interactions.

---

## Getting Started

### Prerequisites

- Go 1.21 or later
- Python 3.9 or later (for LiteLLM)
- Git
- A text editor or IDE

### Fork and Clone

1. Fork the repository on GitHub
2. Clone your fork:

```bash
git clone https://github.com/YOUR_USERNAME/hive.git
cd hive
```

3. Add upstream remote:

```bash
git remote add upstream https://github.com/ORIGINAL_OWNER/hive.git
```

---

## Development Setup

### Install Dependencies

```bash
# Go dependencies
go mod download

# Python dependencies (for LiteLLM)
pip install litellm
```

### Build Hive

```bash
go build -o bin/hive ./cmd/hive
```

### Run Tests

```bash
go test ./...
```

### Run Locally

```bash
./bin/hive --help
```

---

## Project Structure

```
hive/
├── cmd/
│   └── hive/           # CLI entry point
├── internal/
│   ├── config/         # Configuration management
│   ├── context/        # Context engine
│   ├── workflow/       # Workflow engine
│   ├── llm/            # LiteLLM integration
│   ├── tools/          # Tool system
│   └── ui/             # TUI components
├── pkg/                # Public packages
├── docs/               # Documentation
├── examples/           # Example workflows
└── tests/              # Integration tests
```

---

## Making Changes

### Create a Branch

```bash
git checkout -b feature/your-feature-name
```

### Branch Naming

- `feature/` - New features
- `fix/` - Bug fixes
- `docs/` - Documentation changes
- `refactor/` - Code refactoring
- `test/` - Test additions or changes

### Commit Messages

Follow conventional commits:

```
type(scope): subject

body (optional)

footer (optional)
```

**Types:**
- `feat`: New feature
- `fix`: Bug fix
- `docs`: Documentation
- `style`: Formatting, missing semicolons, etc.
- `refactor`: Code restructuring
- `test`: Adding tests
- `chore`: Maintenance

**Examples:**

```
feat(context): add file content extraction

Implement file content collector that respects
include/exclude patterns from config.

Closes #123
```

```
fix(workflow): handle nil context gracefully

Previously would panic if context was nil. Now
returns appropriate error.
```

---

## Testing

### Running Tests

```bash
# All tests
go test ./...

# Specific package
go test ./internal/context

# With coverage
go test -cover ./...

# Verbose output
go test -v ./...
```

### Writing Tests

- Write table-driven tests where appropriate
- Test both success and failure cases
- Use descriptive test names
- Include edge cases

**Example:**

```go
func TestContextExtractor_Extract(t *testing.T) {
    tests := []struct {
        name     string
        response string
        schema   ExtractionSchema
        want     ExtractedContext
        wantErr  bool
    }{
        {
            name:     "valid extraction",
            response: "This is a security concern...",
            schema:   defaultSchema,
            want:     ExtractedContext{...},
            wantErr:  false,
        },
        // More test cases...
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            e := &ContextExtractor{}
            got, err := e.Extract(tt.response, tt.schema)

            if (err != nil) != tt.wantErr {
                t.Errorf("Extract() error = %v, wantErr %v", err, tt.wantErr)
                return
            }

            if !reflect.DeepEqual(got, tt.want) {
                t.Errorf("Extract() = %v, want %v", got, tt.want)
            }
        })
    }
}
```

---

## Submitting Changes

### Before Submitting

1. **Run tests**: `go test ./...`
2. **Format code**: `go fmt ./...`
3. **Run linter**: `golangci-lint run`
4. **Update docs**: If you changed behavior, update relevant documentation
5. **Add tests**: All new code should have tests

### Create Pull Request

1. Push to your fork:

```bash
git push origin feature/your-feature-name
```

2. Create pull request on GitHub
3. Fill out the PR template
4. Link any related issues

### PR Template

```markdown
## Description

Brief description of changes.

## Type of Change

- [ ] Bug fix
- [ ] New feature
- [ ] Breaking change
- [ ] Documentation update

## Testing

How has this been tested?

## Checklist

- [ ] Tests pass
- [ ] Code formatted
- [ ] Documentation updated
- [ ] No breaking changes (or documented)
```

---

## Coding Standards

### Go Style

Follow standard Go conventions:

- Use `gofmt` for formatting
- Follow [Effective Go](https://golang.org/doc/effective_go)
- Use meaningful variable names
- Write idiomatic Go

### Error Handling

```go
// Good
if err != nil {
    return fmt.Errorf("failed to load config: %w", err)
}

// Bad
if err != nil {
    panic(err)
}
```

### Comments

```go
// Package context provides the context engine for Hive.
//
// The context engine is responsible for collecting, storing,
// and injecting context across workflow steps.
package context

// Extract extracts structured data from an AI response.
//
// It uses a cheap model to parse the response according to
// the provided schema and returns structured context.
func (e *ContextExtractor) Extract(response string, schema ExtractionSchema) (ExtractedContext, error) {
    // Implementation...
}
```

### Logging

Use structured logging:

```go
log.Info("executing workflow",
    "workflow", workflow.Name,
    "step", step.Name,
    "model", step.Model,
)
```

---

## Documentation

### Code Documentation

- Document all exported functions, types, and constants
- Include examples for complex functions
- Keep comments up to date with code changes

### User Documentation

- Update relevant `.md` files in `docs/`
- Add examples for new features
- Update README if adding major features

### Workflow Examples

When adding workflow examples:

1. Add to `examples/workflows/`
2. Include comments explaining each part
3. Document in `docs/EXAMPLES.md`

---

## Areas for Contribution

### High Priority

- [ ] Context extraction improvements
- [ ] Additional workflow step types
- [ ] More built-in tools
- [ ] Performance optimizations
- [ ] Test coverage improvements

### Medium Priority

- [ ] CLI UX improvements
- [ ] Additional workflow templates
- [ ] Documentation improvements
- [ ] Example workflows

### Good First Issues

Look for issues labeled `good-first-issue` on GitHub. These are typically:

- Documentation improvements
- Adding tests
- Small bug fixes
- Adding examples

---

## Questions?

- Open an issue for discussion
- Check existing issues and PRs
- Read the documentation

---

## License

By contributing, you agree that your contributions will be licensed under the MIT License.

---

Thank you for contributing to Hive! 🐝
