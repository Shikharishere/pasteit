package store

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

type CacheStore interface {
	Fetch(ctx context.Context, key string) (string, error)
	Cache(ctx context.Context, key, value string, ttl time.Duration) error
	Invalidate(ctx context.Context, key string) error
	Incr(ctx context.Context, key string) (error)
}

type RedisStore struct {
	Client *redis.Client
}

func ConnectRedis(ctx context.Context, uri string) (*RedisStore, error) {
	opt, err := redis.ParseURL(uri)

	if err !=  nil {
		return nil, err
	}

	client := redis.NewClient(opt)

	if res := client.Ping(ctx); res.Err() != nil {
		return nil, res.Err()
	}

	return &RedisStore{Client: client}, nil
}

func (r *RedisStore) Cache(ctx context.Context, key, value string, ttl time.Duration) (error) {
	err := r.Client.Set(ctx, key, value, ttl)

	if err != nil {
		return err.Err()
	}

	return nil
}

func (r *RedisStore) Fetch(ctx context.Context, key string) (string, error) {
	val, err := r.Client.Get(ctx, key).Result()

	if err != nil {
		return "", err
	}

	return val, err
}

func (r *RedisStore) Invalidate(ctx context.Context, key string) (error) {
	err := r.Client.Del(ctx, key)

	if err != nil {
		return err.Err()
	}

	return nil;
}

func (r *RedisStore) Incr(ctx context.Context, key string) (error) {
	err := r.Client.Incr(ctx, key)

	if err != nil {
		return err.Err()
	}

	return nil
}