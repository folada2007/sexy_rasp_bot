package main

import (
	"context"
	"fmt"
	"os"

	"github.com/folada2007/sexy_rasp_bot/internal/application/bot"
	"github.com/folada2007/sexy_rasp_bot/internal/bot/handler/middleware"
	"github.com/folada2007/sexy_rasp_bot/internal/domain/repo/logger"
	redisPkg "github.com/redis/go-redis/v9"

	"github.com/folada2007/sexy_rasp_bot/internal/infrastructure/config"
	"github.com/folada2007/sexy_rasp_bot/internal/infrastructure/logger/logrus"
	"github.com/folada2007/sexy_rasp_bot/internal/infrastructure/repositories"
	chrome "github.com/folada2007/sexy_rasp_bot/internal/infrastructure/services/open_chrome_service"

	"github.com/folada2007/sexy_rasp_bot/internal/infrastructure/repositories/redis"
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

	client := chrome.GetSafeClient(log, "2b1456736a34ff8f1beab066830fad98")
	defer client.Close()

	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	log.Info(cfg.Telegram.TelegramToken)

	redisClient := redisPkg.NewClient(&redisPkg.Options{
		Addr:     cfg.Redis.Addr,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB})

	sheduleAPIRepository := repositories.NewScheduleAPIRepository(log, "https://mfc.samgk.ru", client)
	bs := services.NewBotService(log, sheduleAPIRepository)
	userRepository := redis.NewRedisConnection(redisClient, log)
	us := services.NewUserService(userRepository)
	middle := middleware.NewFMSMiddleware(us, log)

	pong, err := redisClient.Ping(context.Background()).Result()
	if err != nil {
		log.Error("Redis connection error: ", logger.Field{
			"err": err,
		})
	}
	log.Info("Redis connected:" + pong)

	bot, err := bot.NewBotApi(
		bot.WithLogger(log),
		bot.WithConfiguration(cfg),
		bot.WithSheduleAPIRepository(sheduleAPIRepository),
		bot.WithBotServices(bs),
		bot.WithUserService(us),
		bot.WithFSMMiddleware(middle),
		bot.WithSafeClient(client),
	)

	if err != nil {
		log.Error("error configure bot app with options:" + err.Error())
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	notifier := &chrome.TelegramNotifier{
		Token:  cfg.Telegram.TelegramToken,
		ChatID: fmt.Sprintf("%d", cfg.Telegram.TelegramAdmin),
	}

	go client.Watchdog(notifier)

	bot.Run(ctx)
}
