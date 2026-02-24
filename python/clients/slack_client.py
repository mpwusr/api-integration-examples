"""Slack Web API client — messaging, channels, users."""

import httpx
from config import require_env

BASE_URL = "https://slack.com/api"


def _headers() -> dict:
    return {
        "Authorization": f"Bearer {require_env('SLACK_BOT_TOKEN')}",
        "Content-Type": "application/json; charset=utf-8",
    }


def send_message(channel: str, text: str) -> dict:
    resp = httpx.post(
        f"{BASE_URL}/chat.postMessage",
        headers=_headers(),
        json={"channel": channel, "text": text},
    )
    resp.raise_for_status()
    data = resp.json()
    if not data["ok"]:
        raise RuntimeError(f"Slack API error: {data['error']}")
    return data


def list_channels(limit: int = 20) -> list[dict]:
    resp = httpx.get(
        f"{BASE_URL}/conversations.list",
        headers=_headers(),
        params={"limit": limit, "types": "public_channel,private_channel"},
    )
    resp.raise_for_status()
    data = resp.json()
    if not data["ok"]:
        raise RuntimeError(f"Slack API error: {data['error']}")
    return data["channels"]


def get_channel_history(channel: str, limit: int = 10) -> list[dict]:
    resp = httpx.get(
        f"{BASE_URL}/conversations.history",
        headers=_headers(),
        params={"channel": channel, "limit": limit},
    )
    resp.raise_for_status()
    data = resp.json()
    if not data["ok"]:
        raise RuntimeError(f"Slack API error: {data['error']}")
    return data["messages"]


def list_users() -> list[dict]:
    resp = httpx.get(f"{BASE_URL}/users.list", headers=_headers())
    resp.raise_for_status()
    data = resp.json()
    if not data["ok"]:
        raise RuntimeError(f"Slack API error: {data['error']}")
    return data["members"]


if __name__ == "__main__":
    channel_id = require_env("SLACK_CHANNEL_ID")
    result = send_message(channel_id, "Hello from the API integration example!")
    print(f"Message sent: ts={result['ts']}")
