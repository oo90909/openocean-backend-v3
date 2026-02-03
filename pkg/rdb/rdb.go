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
	return rdb.Set(context.Background(), prefix(key), value, 0).Result()
}

func Get(key string) (string, error) {
	return rdb.Get(context.Background(), prefix(key)).Result()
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

func ScanHash(key string, cursor uint64, count int64) ([]string, uint64, error) {
	return rdb.HScan(context.Background(), prefix(key), cursor, "", count).Result()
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

func ScriptLoad(script string) (string, error) {
	return rdb.ScriptLoad(context.Background(), script).Result()
}

func ExecuteScript(scriptHash string, keys []string, args ...any) (any, error) {
	for i, key := range keys {
		keys[i] = prefix(key)
	}
	return rdb.EvalSha(context.Background(), scriptHash, keys, args...).Result()
}

func GetAllFromSet(key string) ([]string, error) {
	return rdb.SMembers(context.Background(), prefix(key)).Result()
}

func GetSizeOfSet(key string) (int64, error) {
	return rdb.SCard(context.Background(), prefix(key)).Result()
}

func AddToSet(key string, members ...any) (int64, error) {
	return rdb.SAdd(context.Background(), prefix(key), members...).Result()
}

func IsMemberOfSet(key string, member any) (bool, error) {
	return rdb.SIsMember(context.Background(), prefix(key), member).Result()
}

func init() {
	host, password := config.Redis()
	rdb = redis.NewClient(&redis.Options{
		Addr:     host,
		Password: password,
	})
}
