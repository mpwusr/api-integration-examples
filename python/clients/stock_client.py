"""Alpha Vantage stock market API client."""

import httpx
from config import require_env

BASE_URL = "https://www.alphavantage.co/query"


def _api_key() -> str:
    return require_env("ALPHA_VANTAGE_API_KEY")


def get_quote(symbol: str) -> dict:
    """Get real-time stock quote."""
    resp = httpx.get(
        BASE_URL,
        params={
            "function": "GLOBAL_QUOTE",
            "symbol": symbol,
            "apikey": _api_key(),
        },
    )
    resp.raise_for_status()
    raw = resp.json().get("Global Quote", {})
    return {
        "symbol": raw.get("01. symbol"),
        "open": raw.get("02. open"),
        "high": raw.get("03. high"),
        "low": raw.get("04. low"),
        "price": raw.get("05. price"),
        "volume": raw.get("06. volume"),
        "latest_trading_day": raw.get("07. latest trading day"),
        "previous_close": raw.get("08. previous close"),
        "change": raw.get("09. change"),
        "change_percent": raw.get("10. change percent"),
    }


def search_symbol(keywords: str) -> list[dict]:
    """Search for stock symbols by company name or keyword."""
    resp = httpx.get(
        BASE_URL,
        params={
            "function": "SYMBOL_SEARCH",
            "keywords": keywords,
            "apikey": _api_key(),
        },
    )
    resp.raise_for_status()
    return resp.json().get("bestMatches", [])


def get_daily_history(symbol: str, outputsize: str = "compact") -> dict:
    """Get daily OHLCV history. outputsize: 'compact' (100 days) or 'full'."""
    resp = httpx.get(
        BASE_URL,
        params={
            "function": "TIME_SERIES_DAILY",
            "symbol": symbol,
            "outputsize": outputsize,
            "apikey": _api_key(),
        },
    )
    resp.raise_for_status()
    return resp.json().get("Time Series (Daily)", {})


if __name__ == "__main__":
    quote = get_quote("AAPL")
    print(f"AAPL: ${quote['price']} ({quote['change_percent']})")
