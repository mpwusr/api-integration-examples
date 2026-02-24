package clients

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

const slackBaseURL = "https://slack.com/api"

type SlackClient struct {
	BotToken   string
	HTTPClient *http.Client
}

type SlackMessage struct {
	OK      bool   `json:"ok"`
	Error   string `json:"error,omitempty"`
	TS      string `json:"ts,omitempty"`
	Channel string `json:"channel,omitempty"`
}

type SlackChannel struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func NewSlackClient(botToken string) *SlackClient {
	return &SlackClient{
		BotToken:   botToken,
		HTTPClient: &http.Client{},
	}
}

func (c *SlackClient) doPost(path string, body any) (*http.Response, error) {
	data, _ := json.Marshal(body)
	req, err := http.NewRequest("POST", slackBaseURL+path, bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.BotToken)
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	return c.HTTPClient.Do(req)
}

func (c *SlackClient) doGet(path string) (*http.Response, error) {
	req, err := http.NewRequest("GET", slackBaseURL+path, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.BotToken)
	return c.HTTPClient.Do(req)
}

func (c *SlackClient) SendMessage(channel, text string) (*SlackMessage, error) {
	payload := map[string]string{"channel": channel, "text": text}
	resp, err := c.doPost("/chat.postMessage", payload)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var msg SlackMessage
	if err := json.NewDecoder(resp.Body).Decode(&msg); err != nil {
		return nil, err
	}
	if !msg.OK {
		return nil, fmt.Errorf("slack API error: %s", msg.Error)
	}
	return &msg, nil
}

func (c *SlackClient) ListChannels(limit int) ([]SlackChannel, error) {
	resp, err := c.doGet(fmt.Sprintf("/conversations.list?limit=%d&types=public_channel,private_channel", limit))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result struct {
		OK       bool           `json:"ok"`
		Error    string         `json:"error,omitempty"`
		Channels []SlackChannel `json:"channels"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	if !result.OK {
		return nil, fmt.Errorf("slack API error: %s", result.Error)
	}
	return result.Channels, nil
}
