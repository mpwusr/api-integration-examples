"""Anthropic API client — messages, streaming."""

import anthropic
from config import require_env


def _client() -> anthropic.Anthropic:
    return anthropic.Anthropic(api_key=require_env("ANTHROPIC_API_KEY"))


def chat(prompt: str, model: str = "claude-sonnet-4-20250514", max_tokens: int = 1024) -> str:
    resp = _client().messages.create(
        model=model,
        max_tokens=max_tokens,
        messages=[{"role": "user", "content": prompt}],
    )
    return resp.content[0].text


def chat_with_system(system: str, user: str, model: str = "claude-sonnet-4-20250514") -> str:
    resp = _client().messages.create(
        model=model,
        max_tokens=1024,
        system=system,
        messages=[{"role": "user", "content": user}],
    )
    return resp.content[0].text


def chat_stream(prompt: str, model: str = "claude-sonnet-4-20250514") -> str:
    """Stream a response and return the full text."""
    collected = []
    with _client().messages.stream(
        model=model,
        max_tokens=1024,
        messages=[{"role": "user", "content": prompt}],
    ) as stream:
        for text in stream.text_stream:
            collected.append(text)
            print(text, end="", flush=True)
    print()
    return "".join(collected)


if __name__ == "__main__":
    answer = chat("What is the capital of France? Reply in one sentence.")
    print(answer)
