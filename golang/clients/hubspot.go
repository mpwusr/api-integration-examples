package clients

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

const hubspotBaseURL = "https://api.hubapi.com/crm/v3"

type HubSpotClient struct {
	AccessToken string
	HTTPClient  *http.Client
}

type HubSpotContact struct {
	ID         string            `json:"id"`
	Properties map[string]string `json:"properties"`
}

type hubspotListResp struct {
	Results []HubSpotContact `json:"results"`
}

func NewHubSpotClient(accessToken string) *HubSpotClient {
	return &HubSpotClient{
		AccessToken: accessToken,
		HTTPClient:  &http.Client{},
	}
}

func (c *HubSpotClient) doReq(method, path string, body any) (*http.Response, error) {
	url := hubspotBaseURL + path

	var req *http.Request
	var err error
	if body != nil {
		data, _ := json.Marshal(body)
		req, err = http.NewRequest(method, url, bytes.NewReader(data))
	} else {
		req, err = http.NewRequest(method, url, nil)
	}
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.AccessToken)
	req.Header.Set("Content-Type", "application/json")
	return c.HTTPClient.Do(req)
}

func (c *HubSpotClient) ListContacts(limit int) ([]HubSpotContact, error) {
	resp, err := c.doReq("GET", fmt.Sprintf("/objects/contacts?limit=%d&properties=email,firstname,lastname", limit), nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result hubspotListResp
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	return result.Results, nil
}

func (c *HubSpotClient) CreateContact(email, firstName, lastName string) (*HubSpotContact, error) {
	payload := map[string]any{
		"properties": map[string]string{
			"email":     email,
			"firstname": firstName,
			"lastname":  lastName,
		},
	}
	resp, err := c.doReq("POST", "/objects/contacts", payload)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var contact HubSpotContact
	if err := json.NewDecoder(resp.Body).Decode(&contact); err != nil {
		return nil, err
	}
	return &contact, nil
}

func (c *HubSpotClient) ListDeals(limit int) ([]HubSpotContact, error) {
	resp, err := c.doReq("GET", fmt.Sprintf("/objects/deals?limit=%d&properties=dealname,amount,dealstage", limit), nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result hubspotListResp
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	return result.Results, nil
}
