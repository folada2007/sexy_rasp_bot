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
	Client *rdb.Client
	Logger logger.Logger
}

func NewRedisConnection(client *rdb.Client, logger logger.Logger) *Redis {
	return &Redis{
		Client: client,
		Logger: logger,
	}
}

func (r *Redis) SetUserState(user model.User) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	cmd := r.Client.HSet(ctx, fmt.Sprintf("user:%s", user.UserName), map[string]interface{}{
		"id":    user.Id,
		"state": string(user.State),
	})

	if cmd.Err() != nil {
		r.Logger.Error("redis set failed", logger.Field{
			"err":   cmd.Err(),
			"id":    user.Id,
			"state": user.State,
		})
		return cmd.Err()
	}

	return nil
}

func (r *Redis) GetUserState(userName string) (model.UserState, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	val, err := r.Client.HGet(ctx, fmt.Sprintf("user:%s", userName), "state").Result()
	if err == rdb.Nil {
		return model.StateIdle, nil
	}

	if err != nil {
		return model.StateIdle, err
	}

	return model.UserState(val), nil
}
