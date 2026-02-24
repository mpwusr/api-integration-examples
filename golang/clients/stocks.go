package clients

import (
	"encoding/json"
	"fmt"
	"net/http"
)

const alphaVantageBaseURL = "https://www.alphavantage.co/query"

type StockClient struct {
	APIKey     string
	HTTPClient *http.Client
}

type StockQuote struct {
	Symbol        string `json:"symbol"`
	Open          string `json:"open"`
	High          string `json:"high"`
	Low           string `json:"low"`
	Price         string `json:"price"`
	Volume        string `json:"volume"`
	LatestDay     string `json:"latest_trading_day"`
	PreviousClose string `json:"previous_close"`
	Change        string `json:"change"`
	ChangePercent string `json:"change_percent"`
}

func NewStockClient(apiKey string) *StockClient {
	return &StockClient{
		APIKey:     apiKey,
		HTTPClient: &http.Client{},
	}
}

func (c *StockClient) GetQuote(symbol string) (*StockQuote, error) {
	url := fmt.Sprintf("%s?function=GLOBAL_QUOTE&symbol=%s&apikey=%s", alphaVantageBaseURL, symbol, c.APIKey)
	resp, err := c.HTTPClient.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var raw struct {
		GlobalQuote map[string]string `json:"Global Quote"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, err
	}

	q := raw.GlobalQuote
	return &StockQuote{
		Symbol:        q["01. symbol"],
		Open:          q["02. open"],
		High:          q["03. high"],
		Low:           q["04. low"],
		Price:         q["05. price"],
		Volume:        q["06. volume"],
		LatestDay:     q["07. latest trading day"],
		PreviousClose: q["08. previous close"],
		Change:        q["09. change"],
		ChangePercent: q["10. change percent"],
	}, nil
}

func (c *StockClient) SearchSymbol(keywords string) ([]map[string]string, error) {
	url := fmt.Sprintf("%s?function=SYMBOL_SEARCH&keywords=%s&apikey=%s", alphaVantageBaseURL, keywords, c.APIKey)
	resp, err := c.HTTPClient.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var raw struct {
		BestMatches []map[string]string `json:"bestMatches"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, err
	}
	return raw.BestMatches, nil
}
