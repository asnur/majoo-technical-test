package injection

import (
	"context"

	"github.com/asnur/majoo-technical-test/pkg/config"
	"github.com/redis/go-redis/v9"
)

type (
	Redis struct {
		DB *redis.Client
	}
)

func NewRedis(config config.RedisConfig) (Redis, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     config.RedisAddress,
		Password: config.RedisPassword,
		DB:       config.RedisDatabase,
	})

	if err := rdb.Ping(context.Background()).Err(); err != nil {
		return Redis{}, err
	}

	return Redis{DB: rdb}, nil
}
