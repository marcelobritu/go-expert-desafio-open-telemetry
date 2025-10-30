package services

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"github.com/marcelobritu/go-expert-desafio-open-telemetry/service-b/internal/models"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

type WeatherService struct {
	apiKey     string
	baseURL    string
	httpClient *http.Client
}

func NewWeatherService(apiKey string, httpClient *http.Client) *WeatherService {
	return &WeatherService{
		apiKey:     apiKey,
		baseURL:    "http://api.weatherapi.com/v1",
		httpClient: httpClient,
	}
}

func (s *WeatherService) GetCurrentWeather(ctx context.Context, location string) (*models.WeatherResponse, error) {
	tracer := otel.Tracer("service-b")
	ctx, span := tracer.Start(ctx, "fetch-weather-data")
	defer span.End()

	span.SetAttributes(attribute.String("weather.location", location))

	params := url.Values{}
	params.Add("key", s.apiKey)
	params.Add("q", location)
	params.Add("aqi", "no")

	url := fmt.Sprintf("%s/current.json?%s", s.baseURL, params.Encode())

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		span.SetAttributes(attribute.String("error", "failed_to_create_request"))
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		span.SetAttributes(attribute.String("error", "request_failed"))
		return nil, fmt.Errorf("failed to fetch weather data: %w", err)
	}
	defer resp.Body.Close()

	span.SetAttributes(attribute.Int("http.status_code", resp.StatusCode))

	if resp.StatusCode != http.StatusOK {
		span.SetAttributes(attribute.String("error", "non_200_status"))
		return nil, fmt.Errorf("weather API returned status %d", resp.StatusCode)
	}

	var weatherResponse models.WeatherResponse
	if err := json.NewDecoder(resp.Body).Decode(&weatherResponse); err != nil {
		span.SetAttributes(attribute.String("error", "decode_failed"))
		return nil, fmt.Errorf("failed to decode weather response: %w", err)
	}

	span.SetAttributes(
		attribute.Float64("weather.temp_c", weatherResponse.Current.TempC),
		attribute.String("weather.city", weatherResponse.Location.Name),
	)

	return &weatherResponse, nil
}

func (s *WeatherService) ConvertTemperatures(city string, tempC float64) *models.TemperatureResponse {
	tempF := tempC*1.8 + 32
	tempK := tempC + 273

	return &models.TemperatureResponse{
		City:  city,
		TempC: tempC,
		TempF: tempF,
		TempK: tempK,
	}
}
