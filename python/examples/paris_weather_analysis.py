#!/usr/bin/env python3
"""
Fetch the past 7 days of Paris weather from Open-Meteo,
load into a pandas DataFrame, compute averages, plot max/min/avg
temperatures, and export to CSV.

No API key required — Open-Meteo is free and open.

Usage:
    pip install requests pandas matplotlib
    python paris_weather_analysis.py
"""

import os
import requests
import pandas as pd
import matplotlib.pyplot as plt
from datetime import datetime, timedelta

# ── 1. Fetch weather data ────────────────────────────────────────
today = datetime.now()
week_ago = today - timedelta(days=7)

start_date = week_ago.strftime("%Y-%m-%d")
end_date = today.strftime("%Y-%m-%d")

url = (
    "https://api.open-meteo.com/v1/forecast"
    f"?latitude=48.85&longitude=2.35"
    f"&start_date={start_date}&end_date={end_date}"
    f"&daily=temperature_2m_max,temperature_2m_min"
)

response = requests.get(url)
response.raise_for_status()
data = response.json()

# ── 2. Process with pandas ───────────────────────────────────────
df = pd.DataFrame(
    {
        "date": pd.to_datetime(data["daily"]["time"]),
        "max_temp": data["daily"]["temperature_2m_max"],
        "min_temp": data["daily"]["temperature_2m_min"],
    }
)

df["avg_temp"] = (df["max_temp"] + df["min_temp"]) / 2

# ── 3. Create visualization ─────────────────────────────────────
plt.figure(figsize=(10, 6))
plt.plot(df["date"], df["max_temp"], "r-o", label="Max")
plt.plot(df["date"], df["min_temp"], "b-o", label="Min")
plt.plot(df["date"], df["avg_temp"], "g--", label="Average")

plt.xlabel("Date")
plt.ylabel("Temperature (°C)")
plt.title("Paris Weather — Past Week")
plt.legend()
plt.grid(True, alpha=0.3)
plt.xticks(rotation=45)
plt.tight_layout()

# ── 4. Save everything ──────────────────────────────────────────
os.makedirs("data", exist_ok=True)

plt.savefig("data/weather_chart.png", dpi=150)
df.to_csv("data/paris_weather.csv", index=False)

print(f"Average temperature: {df['avg_temp'].mean():.1f}°C")
print("Files saved in 'data' folder")
