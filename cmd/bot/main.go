package main

import (
	"context"
	"os"

	"github.com/folada2007/sexy_rasp_bot/cmd/bot/router"
	"github.com/folada2007/sexy_rasp_bot/internal/application/bot"
	"github.com/folada2007/sexy_rasp_bot/internal/domain/repo/logger"

	"github.com/folada2007/sexy_rasp_bot/internal/infrastructure/config"
	"github.com/folada2007/sexy_rasp_bot/internal/infrastructure/logger/logrus"
	"github.com/folada2007/sexy_rasp_bot/internal/infrastructure/repositories"
	"github.com/folada2007/sexy_rasp_bot/internal/infrastructure/services"
)

func buildLogger() logger.Logger {
	loggerCfg := &logrus.Config{
		Level:  "debug",
		Output: os.Stdout,
		Format: "text",
		Caller: true,
		Colors: true,
	}

	log := logrus.NewLogrusLogger(loggerCfg)

	return log
}

func main() {

	log := buildLogger()

	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	log.Info(cfg.Telegram.TelegramToken)

	sheduleAPIRepository := repositories.NewScheduleAPIRepository(log, "https://mfc.samgk.ru/api")
	router := router.NewRouter(log)
	bs := services.NewBotService(log, sheduleAPIRepository)

	bot, err := bot.NewBotApi(
		bot.WithLogger(log),
		bot.WithConfiguration(cfg),
		bot.WithSheduleAPIRepository(sheduleAPIRepository),
		bot.WithRouter(router),
		bot.WithBotServices(bs),
	)

	if err != nil {
		log.Error("error configure bot app with options:" + err.Error())
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	bot.Run(ctx)
}
