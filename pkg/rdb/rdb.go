package rdb

import (
	"context"
	"fmt"

	"backend.v3/config"
	"github.com/redis/go-redis/v9"
)

var rdb *redis.Client

func prefix(value string) string {
	return fmt.Sprintf("openocean:v3:%s", value)
}

func Set(key string, value any) (string, error) {
	return rdb.Set(context.Background(), key, value, 0).Result()
}

func Get(key string) (string, error) {
	return rdb.Get(context.Background(), key).Result()
}

func AddToHash(key string, field any, value any) (int64, error) {
	return rdb.HSet(context.Background(), prefix(key), field, value).Result()
}

func AddMultiToHash(key string, values map[string]any) (int64, error) {
	return rdb.HSet(context.Background(), prefix(key), values).Result()
}

func GetFromHash(key, field string) (string, error) {
	return rdb.HGet(context.Background(), prefix(key), field).Result()
}

func GetMultiFromHash(key string, fields ...string) ([]any, error) {
	return rdb.HMGet(context.Background(), prefix(key), fields...).Result()
}

func Publish(channel string, message any) (int64, error) {
	return rdb.Publish(context.Background(), prefix(channel), message).Result()
}

func Subscribe(channels ...string) *redis.PubSub {
	cs := make([]string, 0, len(channels))
	for _, channel := range channels {
		cs = append(cs, prefix(channel))
	}
	return rdb.Subscribe(context.Background(), cs...)
}

func init() {
	host, password := config.Redis()
	rdb = redis.NewClient(&redis.Options{
		Addr:     host,
		Password: password,
	})
}
