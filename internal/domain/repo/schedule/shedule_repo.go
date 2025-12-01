package schedule

import "github.com/folada2007/sexy_rasp_bot/internal/domain/model"

type Schedule interface {
	FindByGroupId(id int, date string, state model.UserState) (*model.Schedule, error)
	GetGroupId(name string, state model.UserState) (int, error)
	FindByTeacherId(id int, date string)(*model.Schedule, error)
	GetTeacherId(name string) (int, error)
}
