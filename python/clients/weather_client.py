"""Open-Meteo weather API client (free, no API key required)."""

import httpx

BASE_URL = "https://api.open-meteo.com/v1/forecast"


def get_current_weather(lat: float, lon: float) -> dict:
    """Get current weather for a latitude/longitude."""
    resp = httpx.get(
        BASE_URL,
        params={
            "latitude": lat,
            "longitude": lon,
            "current_weather": True,
        },
    )
    resp.raise_for_status()
    data = resp.json()
    cw = data["current_weather"]
    return {
        "latitude": data["latitude"],
        "longitude": data["longitude"],
        "temperature_c": cw["temperature"],
        "windspeed_kmh": cw["windspeed"],
        "weather_code": cw["weathercode"],
        "time": cw["time"],
    }


def get_forecast(lat: float, lon: float, days: int = 7) -> dict:
    """Get daily forecast (max/min temp, precipitation)."""
    resp = httpx.get(
        BASE_URL,
        params={
            "latitude": lat,
            "longitude": lon,
            "daily": "temperature_2m_max,temperature_2m_min,precipitation_sum",
            "forecast_days": days,
        },
    )
    resp.raise_for_status()
    return resp.json()["daily"]


if __name__ == "__main__":
    # New York City
    weather = get_current_weather(40.7128, -74.0060)
    print(f"NYC: {weather['temperature_c']}°C, wind {weather['windspeed_kmh']} km/h")
