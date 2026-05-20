package httpclient

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"weather-api/internal/domain"
)

type httpclientResponse struct {
	City    string `json:"name"`
	Main    `json:"main"`
	Weather []WeatherDesc `json:"weather"`
	Wind
}

type Main struct {
	Temperature float64 `json:"temp"`
	Humidity    int     `json:"humidity"`
}

type Wind struct {
	WindSpeed float64 `json:"speed"`
}

type WeatherDesc struct {
	Description string `json:"description"`
}

type Client struct {
	baseURL string
	apiKey  string
}

func New(baseurl string, apikey string) *Client {
	return &Client{
		baseURL: baseurl,
		apiKey:  apikey,
	}
}

func (c *Client) FetchWeather(ctx context.Context, weather *domain.WeatherRequest) (domain.WeatherResponse, error) {
	real_url := fmt.Sprintf("%s/weather?q=%s&appid=%s", c.baseURL, weather.City, c.apiKey)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, real_url, nil)
	if err != nil {
		return domain.WeatherResponse{}, err
	}

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return domain.WeatherResponse{}, err
	}

	defer response.Body.Close()

	if response.StatusCode == http.StatusOK {
		bodybytes, err := io.ReadAll(response.Body)
		if err != nil {
			return domain.WeatherResponse{}, err
		}

		var Response_Weather httpclientResponse

		if err := json.Unmarshal(bodybytes, &Response_Weather); err != nil {
			return domain.WeatherResponse{}, err
		}

		return domain.WeatherResponse{
			City:        Response_Weather.City,
			Temperature: Response_Weather.Temperature,
			Humidity:    Response_Weather.Humidity,
			Description: Response_Weather.Weather[0].Description,
			WindSpeed:   Response_Weather.WindSpeed,
		}, nil
	}

	return domain.WeatherResponse{}, fmt.Errorf("unexpected status: %d", response.StatusCode)
}
