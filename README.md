# API Integration Examples

Example Python and Go code demonstrating how to call common SaaS and AI APIs.

## APIs Covered

| API | Category | Auth |
|-----|----------|------|
| Shopify Admin | E-commerce | Access token |
| HubSpot CRM | CRM | Bearer token |
| Slack Web API | Messaging | Bot token |
| SendGrid | Email | API key |
| OpenAI | AI / LLM | API key |
| Anthropic | AI / LLM | API key |
| Open-Meteo | Weather | None (free) |
| Alpha Vantage | Stock market | API key (free tier) |

## Setup

```bash
cp .env.example .env
# Fill in your API keys in .env
```

## Python

```bash
cd python
pip install -r requirements.txt

python main.py              # list available demos
python main.py shopify      # run a specific demo
python main.py weather      # no API key needed
python main.py stocks       # requires ALPHA_VANTAGE_API_KEY
```

Each client module can also be run standalone:

```bash
python -m clients.weather_client
python -m clients.openai_client
```

## Go

```bash
cd golang

go run . weather      # no API key needed
go run . stocks       # requires ALPHA_VANTAGE_API_KEY
go run . anthropic    # requires ANTHROPIC_API_KEY
```

## Project Structure

```
.
├── .env.example
├── python/
│   ├── config.py                  # env loader
│   ├── main.py                    # demo runner
│   └── clients/
│       ├── shopify_client.py
│       ├── hubspot_client.py
│       ├── slack_client.py
│       ├── sendgrid_client.py
│       ├── openai_client.py
│       ├── anthropic_client.py
│       ├── weather_client.py
│       └── stock_client.py
└── golang/
    ├── config.go                  # env loader
    ├── main.go                    # demo runner
    └── clients/
        ├── shopify.go
        ├── hubspot.go
        ├── slack.go
        ├── sendgrid.go
        ├── openai.go
        ├── anthropic.go
        ├── weather.go
        └── stocks.go
```
