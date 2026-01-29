package workflow

import (
	"testing"
)

func TestParse(t *testing.T) {
	yaml := `
name: test-workflow
description: "Test workflow"
steps:
  step1:
    model: gpt-4o
    prompt: "Hello"
  step2:
    type: shell
    run: echo "world"
`
	wf, err := Parse([]byte(yaml))
	if err != nil {
		t.Fatalf("Failed to parse workflow: %v", err)
	}

	if wf.Name != "test-workflow" {
		t.Errorf("Expected name 'test-workflow', got %q", wf.Name)
	}

	if len(wf.Steps) != 2 {
		t.Errorf("Expected 2 steps, got %d", len(wf.Steps))
	}

	// Check step1 defaults to ai type
	if wf.Steps["step1"].Type != "ai" {
		t.Errorf("Expected step1 type 'ai', got %q", wf.Steps["step1"].Type)
	}

	// Check step2 is shell type
	if wf.Steps["step2"].Type != "shell" {
		t.Errorf("Expected step2 type 'shell', got %q", wf.Steps["step2"].Type)
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		yaml    string
		wantErr bool
	}{
		{
			name: "valid workflow",
			yaml: `
name: valid
steps:
  step1:
    prompt: "Hello"
`,
			wantErr: false,
		},
		{
			name: "missing name",
			yaml: `
steps:
  step1:
    prompt: "Hello"
`,
			wantErr: true,
		},
		{
			name: "no steps",
			yaml: `
name: no-steps
`,
			wantErr: true,
		},
		{
			name: "missing dependency",
			yaml: `
name: bad-dep
steps:
  step1:
    prompt: "Hello"
    needs: [nonexistent]
`,
			wantErr: true,
		},
		{
			name: "ai step without prompt",
			yaml: `
name: no-prompt
steps:
  step1:
    model: gpt-4o
`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wf, err := Parse([]byte(tt.yaml))
			if err != nil {
				t.Fatalf("Failed to parse: %v", err)
			}
			err = wf.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestGetExecutionOrder(t *testing.T) {
	yaml := `
name: ordered
description: "Test execution order"
steps:
  c:
    prompt: "Step C"
    needs: [a, b]
  a:
    prompt: "Step A"
  b:
    prompt: "Step B"
    needs: [a]
`
	wf, err := Parse([]byte(yaml))
	if err != nil {
		t.Fatalf("Failed to parse: %v", err)
	}

	order, err := wf.GetExecutionOrder()
	if err != nil {
		t.Fatalf("Failed to get execution order: %v", err)
	}

	// Expected order: a, b, c
	expected := []string{"a", "b", "c"}
	if len(order) != len(expected) {
		t.Fatalf("Expected order %v, got %v", expected, order)
	}

	for i, step := range expected {
		if order[i] != step {
			t.Errorf("Expected step %d to be %q, got %q", i, step, order[i])
		}
	}
}

func TestCircularDependency(t *testing.T) {
	yaml := `
name: circular
steps:
  a:
    prompt: "Step A"
    needs: [c]
  b:
    prompt: "Step B"
    needs: [a]
  c:
    prompt: "Step C"
    needs: [b]
`
	wf, err := Parse([]byte(yaml))
	if err != nil {
		t.Fatalf("Failed to parse: %v", err)
	}

	_, err = wf.GetExecutionOrder()
	if err == nil {
		t.Error("Expected error for circular dependency, got nil")
	}
}
