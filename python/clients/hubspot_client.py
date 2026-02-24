"""HubSpot CRM API client — contacts, companies, deals."""

import httpx
from config import require_env

BASE_URL = "https://api.hubapi.com/crm/v3"


def _headers() -> dict:
    return {
        "Authorization": f"Bearer {require_env('HUBSPOT_ACCESS_TOKEN')}",
        "Content-Type": "application/json",
    }


def list_contacts(limit: int = 10) -> list[dict]:
    resp = httpx.get(
        f"{BASE_URL}/objects/contacts",
        headers=_headers(),
        params={"limit": limit, "properties": "email,firstname,lastname,phone"},
    )
    resp.raise_for_status()
    return resp.json()["results"]


def create_contact(email: str, first_name: str = "", last_name: str = "") -> dict:
    payload = {
        "properties": {
            "email": email,
            "firstname": first_name,
            "lastname": last_name,
        }
    }
    resp = httpx.post(f"{BASE_URL}/objects/contacts", headers=_headers(), json=payload)
    resp.raise_for_status()
    return resp.json()


def search_contacts(query: str, limit: int = 10) -> list[dict]:
    payload = {
        "filterGroups": [
            {
                "filters": [
                    {"propertyName": "email", "operator": "CONTAINS_TOKEN", "value": query}
                ]
            }
        ],
        "limit": limit,
    }
    resp = httpx.post(f"{BASE_URL}/objects/contacts/search", headers=_headers(), json=payload)
    resp.raise_for_status()
    return resp.json()["results"]


def list_deals(limit: int = 10) -> list[dict]:
    resp = httpx.get(
        f"{BASE_URL}/objects/deals",
        headers=_headers(),
        params={"limit": limit, "properties": "dealname,amount,dealstage"},
    )
    resp.raise_for_status()
    return resp.json()["results"]


def create_deal(name: str, amount: float, stage: str = "appointmentscheduled") -> dict:
    payload = {
        "properties": {
            "dealname": name,
            "amount": str(amount),
            "dealstage": stage,
        }
    }
    resp = httpx.post(f"{BASE_URL}/objects/deals", headers=_headers(), json=payload)
    resp.raise_for_status()
    return resp.json()


if __name__ == "__main__":
    contacts = list_contacts(limit=3)
    for c in contacts:
        props = c["properties"]
        print(f"{props.get('firstname', '')} {props.get('lastname', '')} — {props.get('email', '')}")
