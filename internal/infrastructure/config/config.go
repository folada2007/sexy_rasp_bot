package config

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
)

type BotConfiguration struct {
	Environment Environment `envconfig:"APP_ENV" default:"development"`

	Telegram struct {
		TelegramToken string `envconfig:"TELEGRAM_BOT_TOKEN" required:"true"`
		TelegramDebug bool   `envconfig:"TELEGRAM_BOT_DEBUG" default:"false"`
		TelegramAdmin int64  `envconfig:"TELEGRAM_ADMIN" required:"true"`
	}

	Logger struct {
		LogLevel string `envconfig:"LOGGER_LEVEL" default:"info"`
	}

	Redis struct {
		Addr     string `envconfig:"REDIS_ADDR"`
		Password string `envconfig:"REDIS_PASSWORD"`
		DB       int    `envconfig:"REDIS_DB"`
	}

	Chrome struct {
		URL    string `envconfig:"CHROME_URL" default:"ws://127.0.0.1:9222"`
		ApiKey string `envconfig:"ANTI_CAPTCHA_API_KEY"`
	}
}

func loadEnvIfExists(filename string) bool {
	if _, err := os.Stat(filename); err == nil {
		if err := godotenv.Load(filename); err != nil {
			log.Printf("Failed to load %s: %v", filename, err)
			return false
		}
		log.Printf("Loaded environment from %s", filename)
		return true
	}
	return false
}

func Load() (*BotConfiguration, error) {
	env := Detect()

	if env.IsDevelopment() {
		loadEnvIfExists(".env")

		log.Printf("Development environment detected, using .env files")
	} else {
		log.Printf("Production environment detected, using system environment variables")
	}

	cfg := &BotConfiguration{}
	if err := envconfig.Process("", cfg); err != nil {
		return nil, fmt.Errorf("failed to process config: %w", err)
	}
	cfg.Environment = env
	return cfg, nil
}
