package user

import "github.com/folada2007/sexy_rasp_bot/internal/domain/model"

type User interface {
	SetUserState(user model.User) error
	GetUserState(userName string) (model.UserState, error)
}
