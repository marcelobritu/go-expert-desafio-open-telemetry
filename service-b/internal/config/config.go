package config

import (
	"log"
	"os"

	"github.com/spf13/viper"
)

type Config struct {
	WeatherAPIKey string
}

func Load() *Config {
	viper.SetConfigName(".env")
	viper.SetConfigType("env")
	viper.AddConfigPath(".")
	viper.AddConfigPath("..")
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		log.Printf("Aviso: Não foi possível carregar arquivo .env: %v", err)
	}

	weatherAPIKey := os.Getenv("WEATHER_API_KEY")
	if weatherAPIKey == "" {
		weatherAPIKey = viper.GetString("WEATHER_API_KEY")
	}

	if weatherAPIKey == "" {
		log.Fatal("WEATHER_API_KEY é obrigatória")
	}

	return &Config{
		WeatherAPIKey: weatherAPIKey,
	}
}
