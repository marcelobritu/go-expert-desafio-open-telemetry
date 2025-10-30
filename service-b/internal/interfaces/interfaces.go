package interfaces

import (
	"context"

	"github.com/marcelobritu/go-expert-desafio-open-telemetry/service-b/internal/models"
)

type WeatherServiceInterface interface {
	GetCurrentWeather(ctx context.Context, location string) (*models.WeatherResponse, error)
	ConvertTemperatures(city string, tempC float64) *models.TemperatureResponse
}

type CEPServiceInterface interface {
	ValidateCEP(cep string) error
	GetLocationByCEP(ctx context.Context, cep string) (*models.CEPResponse, error)
	GetCityName(cepResponse *models.CEPResponse) string
}
