package redis

import (
	"context"
	"fmt"
	"time"

	"gin-web-01/pkg/config"

	"github.com/go-redis/redis/v8"
)

// Client 全局 Redis 客户端
var Client *redis.Client

// Init 初始化 Redis
func Init(cfg config.RedisConfig) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr(),
		Password: cfg.Password,
		DB:       cfg.DB,
		PoolSize: cfg.PoolSize,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("ping redis failed: %w", err)
	}

	Client = client
	return client, nil
}

// Close 关闭 Redis
func Close() error {
	if Client == nil {
		return nil
	}
	return Client.Close()
}

// Set 便捷方法
func Set(ctx context.Context, key string, value interface{}, expire time.Duration) error {
	return Client.Set(ctx, key, value, expire).Err()
}

// Get 便捷方法
func Get(ctx context.Context, key string) (string, error) {
	return Client.Get(ctx, key).Result()
}

// Del 便捷方法
func Del(ctx context.Context, keys ...string) error {
	return Client.Del(ctx, keys...).Err()
}
