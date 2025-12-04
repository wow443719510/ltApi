package cache

import (
    "context"
    "fmt"
    "ltApi/pkg/common/config"
    "github.com/redis/go-redis/v9"
)

func NewRedis(cfg *config.Config) *redis.Client {
    r := cfg.Redis
    c := redis.NewClient(&redis.Options{
        Addr:     fmt.Sprintf("%s:%d", r.Host, r.Port),
        Password: r.Password,
        DB:       r.DB,
        PoolSize: r.PoolSize,
    })
    _ = c.Ping(context.Background()).Err()
    return c
}

