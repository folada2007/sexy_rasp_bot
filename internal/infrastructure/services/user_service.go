package services

import (
	"github.com/folada2007/sexy_rasp_bot/internal/domain/model"
	"github.com/folada2007/sexy_rasp_bot/internal/domain/repo/logger"
	"github.com/folada2007/sexy_rasp_bot/internal/domain/repo/user"
)

type UserService struct {
	logger         logger.Logger
	UserRepository user.User
}

func NewUserService(logger logger.Logger, userRepository user.User) *UserService {
	return &UserService{
		logger:         logger,
		UserRepository: userRepository,
	}
}

func (us *UserService) SetState(id int, usernama, state string) {
	user := model.User{
		Id:       id,
		UserName: usernama,
		State:    model.UserState(state),
	}

	us.UserRepository.SetUserState(user)
}

func (us *UserService) GetState(userName string) (model.UserState, error) {
	state, err := us.UserRepository.GetUserState(userName)
	if err != nil {
		us.logger.Error("error get state from redis", logger.Field{
			"err":       err,
			"user_name": userName,
		})
	}

	return state, nil
}
