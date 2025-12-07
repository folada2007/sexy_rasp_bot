package schedule

import "github.com/folada2007/sexy_rasp_bot/internal/domain/model"

type Schedule interface {
	FindScheduleWithParams(id int, date string, state model.UserState) (*model.Schedule, error)
	FindScheduleByCabinet(cabinet string, date string) (*model.Schedule, error)
	GetCabinet(name string) (string, error)
	GetScheduleId(name string, state model.UserState) (int, error)
}
