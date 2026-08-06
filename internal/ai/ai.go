// Package ai wraps an OpenAI-compatible chat API plus a built-in mock mode so
// the CLI can be demonstrated without any API key. It also provides resilient
// JSON extraction/repair and lightweight response validation.
package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

// Errors returned by this package.
var (
	ErrMissingAPIKey = errors.New("AI API key not configured (set OPENAI_API_KEY, or use --mock)")
	ErrRequestFailed = errors.New("AI API request failed")
	ErrInvalidJSON   = errors.New("AI response is not valid JSON")
)

// Env vars used to configure the real client.
const (
	EnvAPIKey  = "OPENAI_API_KEY"
	EnvBaseURL = "OPENAI_BASE_URL"
	EnvModel   = "OPENAI_MODEL"
)

// Default values when env vars are absent.
const (
	DefaultBaseURL = "https://api.openai.com/v1"
	DefaultModel   = "gpt-4o-mini"
)

// Client talks to an OpenAI-compatible chat-completions endpoint.
type Client struct {
	APIKey     string
	BaseURL    string
	Model      string
	HTTPClient *http.Client
	// Mock, when true, bypasses the network and returns canned responses.
	Mock bool
}

// NewClient builds a Client from environment variables. When mock is true it
// ignores the missing key and routes everything to the mock engine.
func NewClient(mock bool) (*Client, error) {
	apiKey := os.Getenv(EnvAPIKey)
	if !mock && apiKey == "" {
		return nil, ErrMissingAPIKey
	}
	baseURL := os.Getenv(EnvBaseURL)
	if baseURL == "" {
		baseURL = DefaultBaseURL
	}
	model := os.Getenv(EnvModel)
	if model == "" {
		model = DefaultModel
	}
	return &Client{
		APIKey:     apiKey,
		BaseURL:    strings.TrimRight(baseURL, "/"),
		Model:      model,
		HTTPClient: &http.Client{Timeout: 60 * time.Second},
		Mock:       mock,
	}, nil
}

// openAIRequest / openAIResponse model the minimal chat-completions schema.
type openAIRequest struct {
	Model    string    `json:"model"`
	Messages []message `json:"messages"`
}

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type openAIResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

// chat sends a single user prompt and returns the assistant text.
func (c *Client) chat(ctx context.Context, system, user string) (string, error) {
	if c.Mock {
		return mockReply(system, user)
	}

	payload, err := json.Marshal(openAIRequest{
		Model: c.Model,
		Messages: []message{
			{Role: "system", Content: system},
			{Role: "user", Content: user},
		},
	})
	if err != nil {
		return "", fmt.Errorf("%w: marshal request: %v", ErrRequestFailed, err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/chat/completions", bytes.NewReader(payload))
	if err != nil {
		return "", fmt.Errorf("%w: build request: %v", ErrRequestFailed, err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.APIKey)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrRequestFailed, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("%w: read response: %v", ErrRequestFailed, err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("%w: HTTP %d: %s", ErrRequestFailed, resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var parsed openAIResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return "", fmt.Errorf("%w: parse response: %v", ErrRequestFailed, err)
	}
	if parsed.Error != nil && parsed.Error.Message != "" {
		return "", fmt.Errorf("%w: %s", ErrRequestFailed, parsed.Error.Message)
	}
	if len(parsed.Choices) == 0 {
		return "", fmt.Errorf("%w: empty choices in response", ErrRequestFailed)
	}
	return parsed.Choices[0].Message.Content, nil
}
