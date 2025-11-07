package services

import "github.com/folada2007/sexy_rasp_bot/internal/domain/repo"

type BotService struct {
	logger repo.Logger
}

func NewBotService(logger repo.Logger) *BotService {
	return &BotService{
		logger: logger,
	}
}
