package clients

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

const anthropicBaseURL = "https://api.anthropic.com/v1"

type AnthropicClient struct {
	APIKey     string
	HTTPClient *http.Client
}

type anthropicRequest struct {
	Model     string             `json:"model"`
	MaxTokens int                `json:"max_tokens"`
	System    string             `json:"system,omitempty"`
	Messages  []anthropicMessage `json:"messages"`
}

type anthropicMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type anthropicResponse struct {
	Content []struct {
		Text string `json:"text"`
	} `json:"content"`
}

func NewAnthropicClient(apiKey string) *AnthropicClient {
	return &AnthropicClient{
		APIKey:     apiKey,
		HTTPClient: &http.Client{},
	}
}

func (c *AnthropicClient) doRequest(payload anthropicRequest) (string, error) {
	data, _ := json.Marshal(payload)

	req, err := http.NewRequest("POST", anthropicBaseURL+"/messages", bytes.NewReader(data))
	if err != nil {
		return "", err
	}
	req.Header.Set("x-api-key", c.APIKey)
	req.Header.Set("anthropic-version", "2023-06-01")
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("anthropic error: status %d", resp.StatusCode)
	}

	var result anthropicResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}
	if len(result.Content) == 0 {
		return "", fmt.Errorf("no content returned")
	}
	return result.Content[0].Text, nil
}

func (c *AnthropicClient) Chat(prompt, model string) (string, error) {
	if model == "" {
		model = "claude-sonnet-4-20250514"
	}
	return c.doRequest(anthropicRequest{
		Model:     model,
		MaxTokens: 1024,
		Messages:  []anthropicMessage{{Role: "user", Content: prompt}},
	})
}

func (c *AnthropicClient) ChatWithSystem(system, user, model string) (string, error) {
	if model == "" {
		model = "claude-sonnet-4-20250514"
	}
	return c.doRequest(anthropicRequest{
		Model:     model,
		MaxTokens: 1024,
		System:    system,
		Messages:  []anthropicMessage{{Role: "user", Content: user}},
	})
}
