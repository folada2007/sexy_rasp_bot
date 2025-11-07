package main

import (
	"context"
	"os"

	"github.com/folada2007/sexy_rasp_bot/cmd/bot/router"
	"github.com/folada2007/sexy_rasp_bot/internal/application/bot"
	"github.com/folada2007/sexy_rasp_bot/internal/domain/repo"
	"github.com/folada2007/sexy_rasp_bot/internal/infrastructure/config"
	"github.com/folada2007/sexy_rasp_bot/internal/infrastructure/logger/logrus"
	"github.com/folada2007/sexy_rasp_bot/internal/infrastructure/repositories"
)

func buildLogger() repo.Logger {
	loggerCfg := &logrus.Config{
		Level:  "debug",
		Output: os.Stdout,
		Format: "text",
		Caller: true,
		Colors: true,
	}

	logger := logrus.NewLogger(loggerCfg)

	return logger
}

func main() {

	logger := buildLogger()

	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	logger.Info(cfg.Telegram.TelegramToken)

	sheduleAPIRepository := repositories.NewScheduleAPIRepository(logger, "https://mfc.samgk.ru/schedule/api")
	router := router.NewRouter(logger, sheduleAPIRepository)

	bot, err := bot.NewBotApi(
		bot.WithLogger(logger),
		bot.WithConfiguration(cfg),
		bot.WithSheduleAPIRepository(sheduleAPIRepository),
		bot.WithRouter(router))

	if err != nil {
		logger.Error("error configure bot app with options:" + err.Error())
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	bot.Run(ctx)
}
