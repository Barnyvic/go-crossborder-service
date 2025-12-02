package infrastructure

import (
	"context"

	"github.com/redis/go-redis/v9"
	"github.com/victo/go-crossborder-service/config"
)

func NewRedisClient(cfg config.RedisConfig) *redis.Client {
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	return rdb
}

func CheckRedisConnection(ctx context.Context, rdb *redis.Client) error {
	_, err := rdb.Ping(ctx).Result()
	return err
}
