package store

import (
	"context"

	"github.com/redis/go-redis/v9"
)

func ConnectRedis(ctx context.Context, uri string) (*redis.Client, error) {
	opt, err := redis.ParseURL(uri)

	if err !=  nil {
		return nil, err
	}

	client := redis.NewClient(opt)

	if res := client.Ping(ctx); res.Err() != nil {
		return nil, res.Err()
	}

	return client, nil
}