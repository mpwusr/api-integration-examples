package clients

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

const sendgridBaseURL = "https://api.sendgrid.com/v3"

type SendGridClient struct {
	APIKey     string
	FromEmail  string
	HTTPClient *http.Client
}

func NewSendGridClient(apiKey, fromEmail string) *SendGridClient {
	return &SendGridClient{
		APIKey:     apiKey,
		FromEmail:  fromEmail,
		HTTPClient: &http.Client{},
	}
}

func (c *SendGridClient) SendEmail(toEmail, subject, plainText string) (int, error) {
	payload := map[string]any{
		"personalizations": []map[string]any{
			{"to": []map[string]string{{"email": toEmail}}},
		},
		"from":    map[string]string{"email": c.FromEmail},
		"subject": subject,
		"content": []map[string]string{
			{"type": "text/plain", "value": plainText},
		},
	}

	data, _ := json.Marshal(payload)
	req, err := http.NewRequest("POST", sendgridBaseURL+"/mail/send", bytes.NewReader(data))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return resp.StatusCode, fmt.Errorf("sendgrid error: status %d", resp.StatusCode)
	}
	return resp.StatusCode, nil
}

func (c *SendGridClient) GetStats(startDate string) (json.RawMessage, error) {
	req, err := http.NewRequest("GET", fmt.Sprintf("%s/stats?start_date=%s", sendgridBaseURL, startDate), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.APIKey)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result json.RawMessage
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	return result, nil
}
