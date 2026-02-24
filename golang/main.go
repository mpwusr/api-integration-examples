package main

import (
	"encoding/json"
	"fmt"
	"os"

	"api-integration-examples/clients"
)

type demo struct {
	desc string
	run  func() (any, error)
}

func main() {
	LoadEnv()

	demos := map[string]demo{
		"shopify": {
			desc: "Shopify — list products",
			run: func() (any, error) {
				c := clients.NewShopifyClient(RequireEnv("SHOPIFY_STORE_URL"), RequireEnv("SHOPIFY_ACCESS_TOKEN"))
				return c.ListProducts(3)
			},
		},
		"hubspot": {
			desc: "HubSpot — list contacts",
			run: func() (any, error) {
				c := clients.NewHubSpotClient(RequireEnv("HUBSPOT_ACCESS_TOKEN"))
				return c.ListContacts(3)
			},
		},
		"slack": {
			desc: "Slack — send message",
			run: func() (any, error) {
				c := clients.NewSlackClient(RequireEnv("SLACK_BOT_TOKEN"))
				return c.SendMessage(RequireEnv("SLACK_CHANNEL_ID"), "Hello from api-integration-examples (Go)!")
			},
		},
		"sendgrid": {
			desc: "SendGrid — send test email",
			run: func() (any, error) {
				c := clients.NewSendGridClient(RequireEnv("SENDGRID_API_KEY"), RequireEnv("SENDGRID_FROM_EMAIL"))
				return c.SendEmail("test@example.com", "API Integration Test (Go)", "Sent from the Go example.")
			},
		},
		"openai": {
			desc: "OpenAI — chat completion",
			run: func() (any, error) {
				c := clients.NewOpenAIClient(RequireEnv("OPENAI_API_KEY"))
				return c.Chat("Say hello in one sentence.", "")
			},
		},
		"anthropic": {
			desc: "Anthropic — chat completion",
			run: func() (any, error) {
				c := clients.NewAnthropicClient(RequireEnv("ANTHROPIC_API_KEY"))
				return c.Chat("Say hello in one sentence.", "")
			},
		},
		"weather": {
			desc: "Open-Meteo — current weather",
			run: func() (any, error) {
				c := clients.NewWeatherClient()
				return c.GetCurrentWeather(40.7128, -74.0060) // NYC
			},
		},
		"stocks": {
			desc: "Alpha Vantage — stock quote",
			run: func() (any, error) {
				c := clients.NewStockClient(RequireEnv("ALPHA_VANTAGE_API_KEY"))
				return c.GetQuote("AAPL")
			},
		},
	}

	if len(os.Args) < 2 {
		fmt.Println("Usage: go run . <demo>\n\nAvailable demos:")
		for key, d := range demos {
			fmt.Printf("  %-12s  %s\n", key, d.desc)
		}
		os.Exit(1)
	}

	name := os.Args[1]
	d, ok := demos[name]
	if !ok {
		fmt.Fprintf(os.Stderr, "unknown demo: %s\n", name)
		os.Exit(1)
	}

	fmt.Printf("Running: %s\n\n", d.desc)
	result, err := d.run()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	out, _ := json.MarshalIndent(result, "", "  ")
	fmt.Println(string(out))
}
