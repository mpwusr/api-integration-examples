#!/usr/bin/env python3
"""Demo runner — pick an API integration to exercise."""

import sys

from clients import shopify_client, hubspot_client, slack_client
from clients import sendgrid_client, openai_client, anthropic_client
from clients import weather_client, stock_client
from config import require_env

DEMOS = {
    "shopify": ("Shopify — list products", lambda: shopify_client.list_products(limit=3)),
    "hubspot": ("HubSpot — list contacts", lambda: hubspot_client.list_contacts(limit=3)),
    "slack": (
        "Slack — send message",
        lambda: slack_client.send_message(
            require_env("SLACK_CHANNEL_ID"), "Hello from api-integration-examples!"
        ),
    ),
    "sendgrid": (
        "SendGrid — send test email",
        lambda: sendgrid_client.send_email(
            to_email="test@example.com",
            subject="API Integration Test",
            plain_text="Sent from the example repo.",
        ),
    ),
    "openai": (
        "OpenAI — chat completion",
        lambda: openai_client.chat("Say hello in one sentence."),
    ),
    "anthropic": (
        "Anthropic — chat completion",
        lambda: anthropic_client.chat("Say hello in one sentence."),
    ),
    "weather": (
        "Open-Meteo — current weather (NYC)",
        lambda: weather_client.get_current_weather(40.7128, -74.0060),
    ),
    "stocks": (
        "Alpha Vantage — stock quote (AAPL)",
        lambda: stock_client.get_quote("AAPL"),
    ),
}


def main() -> None:
    if len(sys.argv) < 2 or sys.argv[1] not in DEMOS:
        print("Usage: python main.py <demo>\n")
        print("Available demos:")
        for key, (desc, _) in DEMOS.items():
            print(f"  {key:12s}  {desc}")
        sys.exit(1)

    name = sys.argv[1]
    desc, fn = DEMOS[name]
    print(f"Running: {desc}\n")
    result = fn()
    print(result)


if __name__ == "__main__":
    main()
