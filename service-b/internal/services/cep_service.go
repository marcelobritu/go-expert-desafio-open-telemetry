package services

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/marcelobritu/go-expert-desafio-open-telemetry/service-b/internal/models"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

type CEPService struct {
	baseURL    string
	httpClient *http.Client
}

func NewCEPService(httpClient *http.Client) *CEPService {
	return &CEPService{
		baseURL:    "https://viacep.com.br/ws",
		httpClient: httpClient,
	}
}

func (s *CEPService) ValidateCEP(cep string) error {
	cleanCEP := regexp.MustCompile(`\D`).ReplaceAllString(cep, "")

	if len(cleanCEP) != 8 {
		return fmt.Errorf("invalid zipcode")
	}

	return nil
}

func (s *CEPService) GetLocationByCEP(ctx context.Context, cep string) (*models.CEPResponse, error) {
	tracer := otel.Tracer("service-b")
	ctx, span := tracer.Start(ctx, "fetch-cep-data")
	defer span.End()

	cleanCEP := regexp.MustCompile(`\D`).ReplaceAllString(cep, "")
	span.SetAttributes(attribute.String("cep", cleanCEP))

	url := fmt.Sprintf("%s/%s/json/", s.baseURL, cleanCEP)
	span.SetAttributes(attribute.String("viacep.url", url))

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		span.SetAttributes(attribute.String("error", "failed_to_create_request"))
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		span.SetAttributes(attribute.String("error", "request_failed"))
		return nil, fmt.Errorf("failed to fetch CEP data: %w", err)
	}
	defer resp.Body.Close()

	span.SetAttributes(attribute.Int("http.status_code", resp.StatusCode))

	if resp.StatusCode != http.StatusOK {
		span.SetAttributes(attribute.String("error", "non_200_status"))
		return nil, fmt.Errorf("CEP API returned status %d", resp.StatusCode)
	}

	var cepResponse models.CEPResponse
	if err := json.NewDecoder(resp.Body).Decode(&cepResponse); err != nil {
		span.SetAttributes(attribute.String("error", "decode_failed"))
		return nil, fmt.Errorf("failed to decode CEP response: %w", err)
	}

	if cepResponse.Erro {
		span.SetAttributes(attribute.String("error", "cep_not_found"))
		return nil, fmt.Errorf("can not find zipcode")
	}

	if cepResponse.Localidade == "" {
		span.SetAttributes(attribute.String("error", "empty_localidade"))
		return nil, fmt.Errorf("can not find zipcode")
	}

	span.SetAttributes(
		attribute.String("cep.localidade", cepResponse.Localidade),
		attribute.String("cep.uf", cepResponse.UF),
	)

	return &cepResponse, nil
}

func (s *CEPService) GetCityName(cepResponse *models.CEPResponse) string {
	city := strings.TrimSpace(cepResponse.Localidade)
	state := strings.TrimSpace(cepResponse.UF)

	if city != "" && state != "" {
		return fmt.Sprintf("%s, %s, Brazil", city, state)
	}

	return city
}
