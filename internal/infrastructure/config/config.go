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
	}
	
	Logger struct {
		LogLevel string `envconfig:"LOGGER_LEVEL" default:"info"`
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

