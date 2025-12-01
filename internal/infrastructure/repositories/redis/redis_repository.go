package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/folada2007/sexy_rasp_bot/internal/domain/model"
	"github.com/folada2007/sexy_rasp_bot/internal/domain/repo/logger"
	rdb "github.com/redis/go-redis/v9"
)

type Redis struct {
	client *rdb.Client
	logger logger.Logger
}

func NewRedisConnection(client *rdb.Client, logger logger.Logger) *Redis {
	return &Redis{
		client: client,
		logger: logger,
	}
}

func (r *Redis) AddNewUser(user model.User) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	cmd := r.client.HSet(ctx, fmt.Sprintf("user:%d", user.Id), map[string]interface{}{
		"user_name": user.UserName,
		"state":     string(user.State),
		"date":      user.Date,
	})

	if cmd.Err() != nil {
		r.logger.Error("redis set failed", logger.Field{
			"err":   cmd.Err(),
			"id":    user.Id,
			"state": user.State,
			"date":  user.Date,
		})
		return cmd.Err()
	}

	return nil
}

func (r *Redis) GetUserInfo(id int) (*model.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	data, err := r.client.HGetAll(ctx, fmt.Sprintf("user:%d", id)).Result()

	if len(data) == 0 {
		r.logger.Info("void slice user data", logger.Field{
			"len": len(data),
		})
		return nil, model.ErrUserNotFound
	}

	if err != nil {
		r.logger.Error("failed to get user data from redis", logger.Field{
			"user_id": id,
			"error":   err,
		})
		return nil, fmt.Errorf("get user data: %w", err)
	}

	r.logger.Warn("data", logger.Field{
		"id": id,
		"username" : data["user_name"],
		"state" : data["state"],
		"date" : data["date"],
	})

	return &model.User{
		Id:       id,
		UserName: data["user_name"],
		State:    model.UserState(data["state"]),
		Date:     data["date"],
	}, nil
}

func (r *Redis) SetUserState(id int, state model.UserState) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	err := r.client.HSet(ctx, fmt.Sprintf("user:%d", id), "state", string(state)).Err()
	if err != nil {
		r.logger.Error("error set new state for user:", logger.Field{
			"id":    id,
			"state": string(state),
			"error": err,
		})
		return fmt.Errorf("error: %s", err)
	}

	return nil
}
