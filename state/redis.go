package state

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"backend.v3/constants/chain"
	"backend.v3/pkg/rdb"
	"github.com/redis/go-redis/v9"
)

const channelPayloadSep = "$$"

type update struct {
	field string
	state any
}

type RedisCache struct {
	chainId    chain.ChainId
	protocolCh chan *update
}

func (c *RedisCache) GetProtocolStates(ids ...string) ([]any, error) {
	key := fmt.Sprintf("protocol:%d:states", c.chainId)
	return rdb.GetMultiFromHash(key, ids...)
}

func (c *RedisCache) UpdateProtocolState(id string, state any) {
	c.protocolCh <- &update{id, state}
}

func (c *RedisCache) updateProtocolState() {
	key := fmt.Sprintf("protocol:%d:states", c.chainId)
	channel := fmt.Sprintf("protocol:%d:channel", c.chainId)
	values := make(map[string]any)
	ticker := time.NewTicker(time.Second)
	for {
		select {
		case u := <-c.protocolCh:
			if value, err := json.Marshal(u.state); err == nil {
				values[u.field] = value
			} else {
				l := c.chainId.Logger()
				l.Error().Str("scope", "redis").Str("field", u.field).Err(err)
			}
		case <-ticker.C:
			if len(values) > 0 {
				rdb.AddMultiToHash(key, values)
				for k, v := range values {
					rdb.Publish(channel, strings.Join([]string{k, string(v.([]byte))}, channelPayloadSep))
				}
				clear(values)
			}
		}
	}
}

func (c *RedisCache) SubscribeProtocolStates(cb func(id, value string)) *redis.PubSub {
	return c.subscribe(fmt.Sprintf("protocol:%d:channel", c.chainId), cb)
}

func (c *RedisCache) PublishFactoryState(id string, state any) {
	channel := fmt.Sprintf("factory:%d:channel", c.chainId)
	value, ok := state.(string)
	if !ok {
		v, _ := json.Marshal(state)
		value = string(v)
	}
	rdb.Publish(channel, strings.Join([]string{id, value}, channelPayloadSep))
}

func (c *RedisCache) SubscribeFactoryStates(cb func(id, value string)) *redis.PubSub {
	return c.subscribe(fmt.Sprintf("factory:%d:channel", c.chainId), cb)
}

func (c *RedisCache) subscribe(channel string, cb func(id, value string)) *redis.PubSub {
	pubsub := rdb.Subscribe(channel)
	ch := pubsub.Channel()
	go func() {
		for msg := range ch {
			payload := strings.Split(msg.Payload, channelPayloadSep)
			cb(payload[0], payload[1])
		}
	}()
	logger := c.chainId.Logger()
	logger.Info().Str("scope", "redis").Str("channel", channel).Msg("subscribed")
	return pubsub
}

var redisCacheInstances = chain.NewChainInstances(func(chainId chain.ChainId) (*RedisCache, error) {
	cache := &RedisCache{
		chainId:    chainId,
		protocolCh: make(chan *update, 1024),
	}
	go cache.updateProtocolState()
	return cache, nil
})

func RedisCacheOfChain(chainId chain.ChainId) *RedisCache {
	return redisCacheInstances.InstanceOf(chainId)
}
