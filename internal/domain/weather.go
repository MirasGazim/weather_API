package domain

import (
	"context"
)

type WeatherResponse struct {
	City        string  `json:"city"`
	Temperature float64 `json:"temperature"`
	Humidity    int     `json:"humidity"`
	Description string  `json:"description"`
	WindSpeed   float64 `json:"wind_speed"`
}

type WeatherRequest struct {
	City string `json:"city"`
	Lang string `json:"lang"` // ru, en
}

type WeatherService interface {
	GetWeather(ctx context.Context, request WeatherRequest) (*WeatherResponse, error)
}

type WeatherCache interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key string, value string) error
}
