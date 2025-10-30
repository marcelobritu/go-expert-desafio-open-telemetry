package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/marcelobritu/go-expert-desafio-open-telemetry/service-b/internal/interfaces"
	"github.com/marcelobritu/go-expert-desafio-open-telemetry/service-b/internal/models"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

type WeatherHandler struct {
	weatherService interfaces.WeatherServiceInterface
	cepService     interfaces.CEPServiceInterface
}

func NewWeatherHandler(weatherService interfaces.WeatherServiceInterface, cepService interfaces.CEPServiceInterface) *WeatherHandler {
	return &WeatherHandler{
		weatherService: weatherService,
		cepService:     cepService,
	}
}

func (h *WeatherHandler) GetWeatherByCEP(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	tracer := otel.Tracer("service-b")

	ctx, span := tracer.Start(ctx, "process-weather-request")
	defer span.End()

	var req models.CEPRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		span.SetAttributes(attribute.String("error", "invalid_json"))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnprocessableEntity)
		json.NewEncoder(w).Encode(models.ErrorResponse{
			Message: "invalid zipcode",
		})
		return
	}

	span.SetAttributes(attribute.String("cep", req.CEP))

	if err := h.cepService.ValidateCEP(req.CEP); err != nil {
		span.SetAttributes(attribute.String("error", "invalid_cep_format"))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnprocessableEntity)
		json.NewEncoder(w).Encode(models.ErrorResponse{
			Message: "invalid zipcode",
		})
		return
	}

	cepResponse, err := h.cepService.GetLocationByCEP(ctx, req.CEP)
	if err != nil {
		span.SetAttributes(attribute.String("error", "cep_not_found"))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(models.ErrorResponse{
			Message: "can not find zipcode",
		})
		return
	}

	cityName := h.cepService.GetCityName(cepResponse)
	span.SetAttributes(attribute.String("city", cityName))

	weatherResponse, err := h.weatherService.GetCurrentWeather(ctx, cityName)
	if err != nil {
		span.SetAttributes(attribute.String("error", "weather_fetch_failed"))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(models.ErrorResponse{
			Message: "failed to fetch weather data",
		})
		return
	}

	temperatureResponse := h.weatherService.ConvertTemperatures(
		weatherResponse.Location.Name,
		weatherResponse.Current.TempC,
	)

	span.SetAttributes(
		attribute.Float64("temp_c", temperatureResponse.TempC),
		attribute.Float64("temp_f", temperatureResponse.TempF),
		attribute.Float64("temp_k", temperatureResponse.TempK),
	)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(temperatureResponse)
}
