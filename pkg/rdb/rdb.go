package rdb

import (
	"context"
	"fmt"

	"backend.v3/config"
	"github.com/redis/go-redis/v9"
)

var rdb *redis.Client

func prefixKey(key string) string {
	return fmt.Sprintf("openocean:v3:%s", key)
}

func AddToHash(key string, field any, value any) (int64, error) {
	return rdb.HSet(context.Background(), prefixKey(key), field, value).Result()
}

func AddMultiToHash(key string, values map[string]any) (int64, error) {
	return rdb.HSet(context.Background(), prefixKey(key), values).Result()
}

func GetMultiFromHash(key string, fields ...string) ([]any, error) {
	return rdb.HMGet(context.Background(), prefixKey(key), fields...).Result()
}

func init() {
	host, password := config.Redis()
	rdb = redis.NewClient(&redis.Options{
		Addr:     host,
		Password: password,
	})
}
