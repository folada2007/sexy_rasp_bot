package config

import (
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
}

func Load() (*BotConfiguration, error) {
	_ = godotenv.Load()

	env := Detect()

	cfg := &BotConfiguration{}

	if err := envconfig.Process("", cfg); err != nil {
		return nil, err
	}

	cfg.Environment = env
	return cfg, nil
}
