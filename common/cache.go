package common

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
)

var CacheClient *redis.Client
var CacheEnabled bool

func InitCache() {
	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		CacheEnabled = false
		return
	}

	redisPassword := os.Getenv("REDIS_PASSWORD")
	redisDB := 0
	if dbStr := os.Getenv("REDIS_DB"); dbStr != "" {
		var db int
		fmt.Sscanf(dbStr, "%d", &db)
		redisDB = db
	}

	CacheClient = redis.NewClient(&redis.Options{
		Addr:     redisAddr,
		Password: redisPassword,
		DB:       redisDB,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := CacheClient.Ping(ctx).Result()
	if err != nil {
		fmt.Printf("Warning: Redis connection failed, cache disabled: %v\n", err)
		CacheEnabled = false
		CacheClient = nil
		return
	}

	CacheEnabled = true
	fmt.Println("Redis cache initialized successfully")
}

func GetCache(ctx context.Context, key string, dest interface{}) error {
	if !CacheEnabled || CacheClient == nil {
		return fmt.Errorf("cache disabled")
	}

	data, err := CacheClient.Get(ctx, key).Bytes()
	if err != nil {
		return err
	}

	return json.Unmarshal(data, dest)
}

func SetCache(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	if !CacheEnabled || CacheClient == nil {
		return nil
	}

	data, err := json.Marshal(value)
	if err != nil {
		return err
	}

	return CacheClient.Set(ctx, key, data, ttl).Err()
}

func DeleteCache(ctx context.Context, keys ...string) error {
	if !CacheEnabled || CacheClient == nil {
		return nil
	}

	if len(keys) == 0 {
		return nil
	}

	return CacheClient.Del(ctx, keys...).Err()
}

func DeleteCacheByPattern(ctx context.Context, pattern string) error {
	if !CacheEnabled || CacheClient == nil {
		return nil
	}

	iter := CacheClient.Scan(ctx, 0, pattern, 0).Iterator()
	var keys []string
	for iter.Next(ctx) {
		keys = append(keys, iter.Val())
	}
	if err := iter.Err(); err != nil {
		return err
	}

	if len(keys) > 0 {
		return CacheClient.Del(ctx, keys...).Err()
	}
	return nil
}
