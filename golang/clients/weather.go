package clients

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// WeatherClient uses the Open-Meteo API (free, no key required).
type WeatherClient struct {
	HTTPClient *http.Client
}

type CurrentWeather struct {
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
	Temperature float64 `json:"temperature"`
	WindSpeed   float64 `json:"windspeed"`
	WeatherCode int     `json:"weathercode"`
	Time        string  `json:"time"`
}

func NewWeatherClient() *WeatherClient {
	return &WeatherClient{HTTPClient: &http.Client{}}
}

func (c *WeatherClient) GetCurrentWeather(lat, lon float64) (*CurrentWeather, error) {
	url := fmt.Sprintf(
		"https://api.open-meteo.com/v1/forecast?latitude=%.4f&longitude=%.4f&current_weather=true",
		lat, lon,
	)
	resp, err := c.HTTPClient.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result struct {
		Latitude       float64 `json:"latitude"`
		Longitude      float64 `json:"longitude"`
		CurrentWeather struct {
			Temperature float64 `json:"temperature"`
			WindSpeed   float64 `json:"windspeed"`
			WeatherCode int     `json:"weathercode"`
			Time        string  `json:"time"`
		} `json:"current_weather"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	return &CurrentWeather{
		Latitude:    result.Latitude,
		Longitude:   result.Longitude,
		Temperature: result.CurrentWeather.Temperature,
		WindSpeed:   result.CurrentWeather.WindSpeed,
		WeatherCode: result.CurrentWeather.WeatherCode,
		Time:        result.CurrentWeather.Time,
	}, nil
}

func (c *WeatherClient) GetForecast(lat, lon float64, days int) (json.RawMessage, error) {
	url := fmt.Sprintf(
		"https://api.open-meteo.com/v1/forecast?latitude=%.4f&longitude=%.4f&daily=temperature_2m_max,temperature_2m_min,precipitation_sum&forecast_days=%d",
		lat, lon, days,
	)
	resp, err := c.HTTPClient.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result json.RawMessage
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	return result, nil
}
