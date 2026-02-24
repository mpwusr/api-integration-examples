"""Shopify Admin API client using REST."""

import httpx
from config import require_env


def _headers() -> dict:
    return {
        "X-Shopify-Access-Token": require_env("SHOPIFY_ACCESS_TOKEN"),
        "Content-Type": "application/json",
    }


def _base_url() -> str:
    return f"{require_env('SHOPIFY_STORE_URL')}/admin/api/2024-01"


def list_products(limit: int = 5) -> list[dict]:
    """Fetch products from the store."""
    resp = httpx.get(
        f"{_base_url()}/products.json",
        headers=_headers(),
        params={"limit": limit},
    )
    resp.raise_for_status()
    return resp.json()["products"]


def get_product(product_id: int) -> dict:
    resp = httpx.get(
        f"{_base_url()}/products/{product_id}.json",
        headers=_headers(),
    )
    resp.raise_for_status()
    return resp.json()["product"]


def create_product(title: str, body_html: str = "", vendor: str = "") -> dict:
    payload = {"product": {"title": title, "body_html": body_html, "vendor": vendor}}
    resp = httpx.post(
        f"{_base_url()}/products.json",
        headers=_headers(),
        json=payload,
    )
    resp.raise_for_status()
    return resp.json()["product"]


def list_orders(limit: int = 5, status: str = "any") -> list[dict]:
    resp = httpx.get(
        f"{_base_url()}/orders.json",
        headers=_headers(),
        params={"limit": limit, "status": status},
    )
    resp.raise_for_status()
    return resp.json()["orders"]


if __name__ == "__main__":
    products = list_products()
    for p in products:
        print(f"[{p['id']}] {p['title']} — {p.get('vendor', 'N/A')}")
