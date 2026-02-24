"""OpenAI API client — chat completions, embeddings."""

from openai import OpenAI
from config import require_env


def _client() -> OpenAI:
    return OpenAI(api_key=require_env("OPENAI_API_KEY"))


def chat(prompt: str, model: str = "gpt-4o", max_tokens: int = 1024) -> str:
    resp = _client().chat.completions.create(
        model=model,
        messages=[{"role": "user", "content": prompt}],
        max_tokens=max_tokens,
    )
    return resp.choices[0].message.content


def chat_with_system(system: str, user: str, model: str = "gpt-4o") -> str:
    resp = _client().chat.completions.create(
        model=model,
        messages=[
            {"role": "system", "content": system},
            {"role": "user", "content": user},
        ],
    )
    return resp.choices[0].message.content


def embeddings(texts: list[str], model: str = "text-embedding-3-small") -> list[list[float]]:
    resp = _client().embeddings.create(input=texts, model=model)
    return [item.embedding for item in resp.data]


if __name__ == "__main__":
    answer = chat("What is the capital of France? Reply in one sentence.")
    print(answer)
