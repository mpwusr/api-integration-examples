"""SendGrid email API client."""

import httpx
from config import require_env

BASE_URL = "https://api.sendgrid.com/v3"


def _headers() -> dict:
    return {
        "Authorization": f"Bearer {require_env('SENDGRID_API_KEY')}",
        "Content-Type": "application/json",
    }


def send_email(to_email: str, subject: str, plain_text: str, html: str = "") -> int:
    """Send a single email. Returns the HTTP status code (202 = accepted)."""
    payload = {
        "personalizations": [{"to": [{"email": to_email}]}],
        "from": {"email": require_env("SENDGRID_FROM_EMAIL")},
        "subject": subject,
        "content": [{"type": "text/plain", "value": plain_text}],
    }
    if html:
        payload["content"].append({"type": "text/html", "value": html})

    resp = httpx.post(f"{BASE_URL}/mail/send", headers=_headers(), json=payload)
    resp.raise_for_status()
    return resp.status_code


def list_templates() -> list[dict]:
    resp = httpx.get(
        f"{BASE_URL}/templates",
        headers=_headers(),
        params={"generations": "dynamic", "page_size": 10},
    )
    resp.raise_for_status()
    return resp.json().get("templates", [])


def get_stats(start_date: str) -> list[dict]:
    """Get global email stats. start_date format: YYYY-MM-DD."""
    resp = httpx.get(
        f"{BASE_URL}/stats",
        headers=_headers(),
        params={"start_date": start_date},
    )
    resp.raise_for_status()
    return resp.json()


if __name__ == "__main__":
    status = send_email(
        to_email="test@example.com",
        subject="Test from API integration example",
        plain_text="This is a test email sent via the SendGrid API.",
    )
    print(f"Email send status: {status}")
