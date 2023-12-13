package state

import (
	"encoding/json"
	"fmt"

	"backend.v3/constants/chain"
	"backend.v3/pkg/rdb"
)

type RedisCache struct {
	chainId    chain.ChainId
	updateChan chan update
}

func (c *RedisCache) Update(field string, state any) {
	c.updateChan <- update{field, state}
}

type update struct {
	field string
	state any
}

func (c *RedisCache) handleUpdate() {
	key := fmt.Sprintf("protocol:%d:states", c.chainId)
	for u := range c.updateChan {
		if value, err := json.Marshal(u.state); err == nil {
			rdb.AddToHash(key, u.field, value)
		}
	}
}

var redisCacheInstances = chain.NewChainInstances[*RedisCache](func(chainId chain.ChainId) (*RedisCache, error) {
	cache := &RedisCache{chainId: chainId, updateChan: make(chan update, 16)}
	go cache.handleUpdate()
	return cache, nil
})

func RedisCacheOfChain(chainId chain.ChainId) *RedisCache {
	return redisCacheInstances.InstanceOf(chainId)
}
