package cache

import (
	"context"

	"github.com/redis/go-redis/v9"
)

type Cache struct {
	RDB *redis.Client
	Context context.Context
}

var ctx = context.Background()

func NewRedisClient(options redis.Options) (*Cache, error) {
	rdb := redis.NewClient(&options)
	
	_, err := rdb.Ping(ctx).Result()

	if err != nil {
		return nil, err
	}

	return &Cache{RDB: rdb, Context: ctx}, nil
}