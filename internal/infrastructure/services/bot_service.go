package services

import (
	"fmt"

	"github.com/folada2007/sexy_rasp_bot/internal/domain/group"
	"github.com/folada2007/sexy_rasp_bot/internal/domain/model"
	"github.com/folada2007/sexy_rasp_bot/internal/domain/repo/logger"
	"github.com/folada2007/sexy_rasp_bot/internal/domain/repo/schedule"
)

type BotService struct {
	logger                logger.Logger
	scheduleAPIRepository schedule.Schedule
}

func NewBotService(logger logger.Logger, scheduleAPIRepository schedule.Schedule) *BotService {
	return &BotService{
		logger:                logger,
		scheduleAPIRepository: scheduleAPIRepository,
	}
}

func (bs *BotService) GetShedule(name string, date string, state model.UserState) (*model.Schedule, error) {
	if name == "" {
		bs.logger.Error("group name is nil")
		return nil, fmt.Errorf("group name cannot be nil")
	}

	normalizeGroupName := group.NormalizeString(name)

	id, err := bs.scheduleAPIRepository.GetGroupId(normalizeGroupName, state)
	if err != nil {
		bs.logger.Error("failed get id :", logger.Field{
			"error": err,
		})
		return nil, err
	}

	schedule, err := bs.scheduleAPIRepository.FindByGroupId(id, date, state)
	if err != nil {
		bs.logger.Error("failed get shedule", logger.Field{
			"group_id": id,
			"error":    err,
		})
		return nil, err
	}

	return schedule, nil
}
