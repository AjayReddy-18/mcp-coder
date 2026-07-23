// Package ollama implements llm.Client against a local Ollama server's
// /api/chat endpoint. It is a small hand-rolled HTTP client rather than a
// dependency on github.com/ollama/ollama/api: that module pulls in the
// entire Ollama server (and, as of this writing, requires a newer Go
// toolchain than this project targets) just to get a handful of request/
// response structs that are simple enough to own directly.
package ollama

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"coding-agent/internal/llm"
)

// Client talks to a single Ollama server and model.
type Client struct {
	baseURL    string
	model      string
	httpClient *http.Client
}

// New returns a Client targeting baseURL (e.g. "http://localhost:11434")
// and model (e.g. "qwen2.5-coder:32b-instruct") using a default HTTP
// client. Request cancellation/timeouts are expected to come from the
// context passed to Chat, not from the HTTP client itself, since a model
// generation can legitimately take longer than any fixed timeout.
func New(baseURL, model string) *Client {
	return &Client{baseURL: baseURL, model: model, httpClient: &http.Client{}}
}

// NewWithHTTPClient is like New but lets the caller inject an *http.Client,
// primarily so tests can point at an httptest.Server.
func NewWithHTTPClient(baseURL, model string, httpClient *http.Client) *Client {
	return &Client{baseURL: baseURL, model: model, httpClient: httpClient}
}

// Chat sends the conversation and available tools to Ollama and returns the
// model's next message.
func (c *Client) Chat(ctx context.Context, messages []llm.Message, toolDefs []llm.ToolDefinition) (llm.Message, error) {
	reqBody := chatRequest{
		Model:    c.model,
		Messages: toWireMessages(messages),
		Tools:    toWireTools(toolDefs),
		Stream:   false,
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return llm.Message{}, fmt.Errorf("ollama: encoding chat request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/chat", bytes.NewReader(body))
	if err != nil {
		return llm.Message{}, fmt.Errorf("ollama: building chat request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return llm.Message{}, fmt.Errorf("ollama: chat request failed: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return llm.Message{}, fmt.Errorf("ollama: reading chat response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return llm.Message{}, fmt.Errorf("ollama: chat request returned status %d: %s", resp.StatusCode, string(respBytes))
	}

	var wireResp chatResponse
	if err := json.Unmarshal(respBytes, &wireResp); err != nil {
		return llm.Message{}, fmt.Errorf("ollama: decoding chat response: %w", err)
	}
	if wireResp.Error != "" {
		return llm.Message{}, fmt.Errorf("ollama: %s", wireResp.Error)
	}

	return fromWireMessage(wireResp.Message), nil
}
