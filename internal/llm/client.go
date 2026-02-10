package llm

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Client handles communication with Ollama
type Client struct {
	baseURL string
	model   string
	timeout time.Duration
	client  *http.Client
}

// GenerateRequest is the request payload for Ollama
type GenerateRequest struct {
	Model  string `json:"model"`
	Prompt string `json:"prompt"`
	Stream bool   `json:"stream"`
}

// GenerateResponse is the response from Ollama
type GenerateResponse struct {
	Model     string `json:"model"`
	Response  string `json:"response"`
	Done      bool   `json:"done"`
	Context   []int  `json:"context,omitempty"`
	TotalDuration int64 `json:"total_duration,omitempty"`
}

// CommandResult holds the generated command and metadata
type CommandResult struct {
	Command     string
	Explanation string
	RawResponse string
	Error       error
}

// NewClient creates a new Ollama client
func NewClient(baseURL, model string, timeout time.Duration) *Client {
	if baseURL == "" {
		baseURL = "http://localhost:11434"
	}
	if model == "" {
		model = "llama3.1:8b" // Default model
	}
	if timeout == 0 {
		timeout = 30 * time.Second
	}

	return &Client{
		baseURL: baseURL,
		model:   model,
		timeout: timeout,
		client: &http.Client{
			Timeout: timeout,
		},
	}
}

// Generate sends a prompt to Ollama and returns the complete response
func (c *Client) Generate(prompt string) (string, error) {
	reqBody := GenerateRequest{
		Model:  c.model,
		Prompt: prompt,
		Stream: false, // Non-streaming for simplicity
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	url := c.baseURL + "/api/generate"
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("API error: %s - %s", resp.Status, string(body))
	}

	// Read the response
	var result strings.Builder
	scanner := bufio.NewScanner(resp.Body)

	for scanner.Scan() {
		var genResp GenerateResponse
		if err := json.Unmarshal(scanner.Bytes(), &genResp); err != nil {
			continue
		}
		result.WriteString(genResp.Response)

		if genResp.Done {
			break
		}
	}

	if err := scanner.Err(); err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	return result.String(), nil
}

// GenerateCommand generates a kubectl command from a natural language query
func (c *Client) GenerateCommand(query, context, namespace string) CommandResult {
	prompt := buildKubectlPrompt(query, context, namespace)

	response, err := c.Generate(prompt)
	if err != nil {
		return CommandResult{
			Error: err,
		}
	}

	// Parse the response to extract command
	command, explanation := parseCommandResponse(response)

	return CommandResult{
		Command:     command,
		Explanation: explanation,
		RawResponse: response,
	}
}

// Ping checks if Ollama is accessible
func (c *Client) Ping() error {
	url := c.baseURL + "/api/version"
	resp, err := c.client.Get(url)
	if err != nil {
		return fmt.Errorf("failed to connect to Ollama: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Ollama returned status: %s", resp.Status)
	}

	return nil
}

// ListModels returns available models (future enhancement)
func (c *Client) ListModels() ([]string, error) {
	// Placeholder - Ollama API doesn't have a direct list endpoint via HTTP
	// This would need to parse `ollama list` command output
	return []string{c.model}, nil
}
