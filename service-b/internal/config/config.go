package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	WeatherAPIKey string
}

func Load() *Config {
	// Carregar variáveis do arquivo .env
	if err := godotenv.Load(); err != nil {
		log.Printf("Aviso: Não foi possível carregar arquivo .env: %v", err)
	}

	weatherAPIKey := os.Getenv("WEATHER_API_KEY")
	if weatherAPIKey == "" {
		log.Fatal("WEATHER_API_KEY é obrigatória")
	}

	return &Config{
		WeatherAPIKey: weatherAPIKey,
	}
}
