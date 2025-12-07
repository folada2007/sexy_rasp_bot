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

	switch state {
	case model.StateInputRoom:
		bs.logger.Info("вызов поиска по кабинету")
		return bs.scheduleAPIRepository.FindScheduleByCabinet(name, date)
	default:
		normalizeGroupName := group.NormalizeString(name)
		id, err := bs.scheduleAPIRepository.GetScheduleId(normalizeGroupName, state)
		if err != nil {
			return nil, err
		}
		return bs.scheduleAPIRepository.FindScheduleWithParams(id, date, state)
	}
}

func (bs *BotService) IsGroupValid(name string, state model.UserState) (bool, error) {
	switch state {
	case model.StateInputRoom:
		_, err := bs.scheduleAPIRepository.GetCabinet(name)
		return err == nil, err
	default:
		_, err := bs.scheduleAPIRepository.GetScheduleId(name, state)
		return err == nil, err
	}
}
