package llm

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
)

// Client is a LiteLLM client
type Client struct {
	method  string // "subprocess" or "proxy"
	baseURL string // for proxy mode
}

// Message represents a chat message
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// CompletionRequest is a request to the LLM
type CompletionRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	Temperature float64   `json:"temperature,omitempty"`
	MaxTokens   int       `json:"max_tokens,omitempty"`
}

// Usage represents token usage
type Usage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
}

// CompletionResponse is the response from the LLM
type CompletionResponse struct {
	Content string `json:"content"`
	Usage   Usage  `json:"usage"`
	Cost    float64 `json:"cost"`
	Model   string  `json:"model"`
}

// NewClient creates a new LiteLLM client
func NewClient() *Client {
	return &Client{
		method: "subprocess", // Default to subprocess for simplicity
	}
}

// NewProxyClient creates a client that talks to a LiteLLM proxy
func NewProxyClient(baseURL string) *Client {
	return &Client{
		method:  "proxy",
		baseURL: strings.TrimSuffix(baseURL, "/"),
	}
}

// Complete sends a completion request
func (c *Client) Complete(req CompletionRequest) (*CompletionResponse, error) {
	if c.method == "proxy" {
		return c.completeProxy(req)
	}
	return c.completeSubprocess(req)
}

func (c *Client) completeSubprocess(req CompletionRequest) (*CompletionResponse, error) {
	// Ensure we have at least one message
	if len(req.Messages) == 0 {
		return nil, fmt.Errorf("no messages provided")
	}

	// Use a simple Python one-liner with litellm
	// In production, this would be more robust
	script := `
import sys
import json

# Try to import litellm
try:
    import litellm
    HAS_LITELLM = True
except ImportError:
    HAS_LITELLM = False

req = json.loads(sys.argv[1])

if not HAS_LITELLM:
    # Fallback: return a mock response
    print(json.dumps({
        "content": "[Mock response - litellm not installed] " + req["messages"][-1]["content"][:100],
        "usage": {"input_tokens": 100, "output_tokens": 20},
        "cost": 0.0,
        "model": req.get("model", "unknown")
    }))
    sys.exit(0)

# Call litellm
response = litellm.completion(
    model=req["model"],
    messages=req["messages"],
    temperature=req.get("temperature", 0.7),
    max_tokens=req.get("max_tokens"),
)

result = {
    "content": response.choices[0].message.content,
    "usage": {
        "input_tokens": response.usage.prompt_tokens,
        "output_tokens": response.usage.completion_tokens,
    },
    "cost": litellm.completion_cost(response),
    "model": response.model,
}

print(json.dumps(result))
`

	reqJSON, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	cmd := exec.Command("python", "-c", script, string(reqJSON))
	output, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return nil, fmt.Errorf("python script failed: %s", exitErr.Stderr)
		}
		return nil, fmt.Errorf("failed to run python: %w", err)
	}

	var resp CompletionResponse
	if err := json.Unmarshal(output, &resp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &resp, nil
}

func (c *Client) completeProxy(req CompletionRequest) (*CompletionResponse, error) {
	// This would call the LiteLLM proxy HTTP endpoint
	// For now, return an error
	return nil, fmt.Errorf("proxy mode not yet implemented")
}

// SimpleComplete is a convenience method for single-turn completions
func (c *Client) SimpleComplete(model, prompt string, temperature float64, maxTokens int) (string, error) {
	req := CompletionRequest{
		Model: model,
		Messages: []Message{
			{Role: "user", Content: prompt},
		},
		Temperature: temperature,
		MaxTokens:   maxTokens,
	}

	resp, err := c.Complete(req)
	if err != nil {
		return "", err
	}

	return resp.Content, nil
}

// ExtractStructured extracts structured data from text using an LLM
func (c *Client) ExtractStructured(text string, schema map[string]interface{}) (map[string]interface{}, error) {
	// Build extraction prompt
	schemaJSON, _ := json.MarshalIndent(schema, "", "  ")
	
	prompt := fmt.Sprintf(`Extract structured information from the following text.

Text:
%s

Extract according to this JSON schema:
%s

Return ONLY valid JSON, no other text.`, 
		truncate(text, 4000),
		string(schemaJSON),
	)

	req := CompletionRequest{
		Model: "gpt-4o-mini", // Use cheap model for extraction
		Messages: []Message{
			{Role: "user", Content: prompt},
		},
		Temperature: 0.1, // Low temperature for structured output
		MaxTokens:   2000,
	}

	resp, err := c.Complete(req)
	if err != nil {
		return nil, err
	}

	// Parse the JSON response
	var result map[string]interface{}
	if err := json.Unmarshal([]byte(resp.Content), &result); err != nil {
		// Try to extract JSON from the response if it's wrapped in markdown
		content := extractJSON(resp.Content)
		if err := json.Unmarshal([]byte(content), &result); err != nil {
			return nil, fmt.Errorf("failed to parse extracted JSON: %w", err)
		}
	}

	return result, nil
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "\n... [truncated]"
}

func extractJSON(content string) string {
	// Try to find JSON between code fences
	if idx := bytes.Index([]byte(content), []byte("```json")); idx != -1 {
		start := idx + 7
		if end := bytes.Index([]byte(content)[start:], []byte("```")); end != -1 {
			return string(bytes.TrimSpace([]byte(content)[start : start+end]))
		}
	}
	
	// Try to find JSON between generic code fences
	if idx := bytes.Index([]byte(content), []byte("```")); idx != -1 {
		start := idx + 3
		if end := bytes.Index([]byte(content)[start:], []byte("```")); end != -1 {
			return string(bytes.TrimSpace([]byte(content)[start : start+end]))
		}
	}
	
	// Return as-is
	return strings.TrimSpace(content)
}
