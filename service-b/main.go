package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/marcelobritu/go-expert-desafio-open-telemetry/service-b/internal/config"
	"github.com/marcelobritu/go-expert-desafio-open-telemetry/service-b/internal/handlers"
	"github.com/marcelobritu/go-expert-desafio-open-telemetry/service-b/internal/services"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/zipkin"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	"go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.21.0"
)

func initTracer() (*trace.TracerProvider, error) {
	zipkinURL := os.Getenv("ZIPKIN_URL")
	if zipkinURL == "" {
		zipkinURL = "http://zipkin:9411/api/v2/spans"
	}

	exporter, err := zipkin.New(zipkinURL)
	if err != nil {
		return nil, err
	}

	tp := trace.NewTracerProvider(
		trace.WithBatcher(exporter),
		trace.WithResource(resource.NewWithAttributes(
			semconv.SchemaURL,
			semconv.ServiceName("service-b"),
			semconv.ServiceVersion("1.0.0"),
		)),
	)

	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.TraceContext{})

	return tp, nil
}

func main() {
	cfg := config.Load()

	// Inicializar tracer
	tp, err := initTracer()
	if err != nil {
		log.Fatalf("Erro ao inicializar tracer: %v", err)
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := tp.Shutdown(ctx); err != nil {
			log.Printf("Erro ao fechar tracer: %v", err)
		}
	}()

	// Criar HTTP client com instrumentação OTEL
	httpClient := &http.Client{
		Transport: otelhttp.NewTransport(http.DefaultTransport),
		Timeout:   30 * time.Second,
	}

	weatherService := services.NewWeatherService(cfg.WeatherAPIKey, httpClient)
	cepService := services.NewCEPService(httpClient)
	weatherHandler := handlers.NewWeatherHandler(weatherService, cepService)

	router := chi.NewRouter()
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)

	router.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	router.Post("/", weatherHandler.GetWeatherByCEP)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	log.Printf("Serviço B rodando na porta %s", port)

	// Wrap o router com otelhttp para propagação de contexto
	handler := otelhttp.NewHandler(router, "service-b")

	if err := http.ListenAndServe(":"+port, handler); err != nil {
		log.Fatalf("Erro ao iniciar servidor: %v", err)
	}
}
