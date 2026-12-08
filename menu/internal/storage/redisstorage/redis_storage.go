package redisstorage

import (
	"time"

	"github.com/redis/go-redis/v9"
)

type Redis struct{ Client *redis.Client }

func NewRedisStorage(addr string) *Redis {
	return &Redis{Client: redis.NewClient(&redis.Options{Addr: addr, DialTimeout: time.Second, ReadTimeout: time.Second, WriteTimeout: time.Second, MaxRetries: -1})}
}

func (r *Redis) Close() error { return r.Client.Close() }
