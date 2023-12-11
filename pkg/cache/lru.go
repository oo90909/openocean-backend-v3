package cache

import (
	"sync"

	"github.com/golang/groupcache/lru"
)

// LoadableLRUCache is an LRUCache which will automatically
// load the value with provided Loader if the value hasn't been
// cached yet.
type LoadableLRUCache[K any, V any] struct {
	mu     sync.RWMutex
	data   *lru.Cache // Use LRU Cache to store the entries.
	loader Loader[K, V]
}

// Get returns the value associated with the key if it exists,
// otherwise try to load/cache/return the value through the loading
// function provided when creating the instance of the implementation.
// The function will return the value if it's loaded successfully,
// or the nil value and an error if the value couldn't be loaded.
func (c *LoadableLRUCache[K, V]) Get(key K) (V, error) {
	e := c.getEntry(key, c.loader)
	return e.getOrLoad(c)
}

func (c *LoadableLRUCache[K, V]) GetOrLoad(key K, loader Loader[K, V]) (V, error) {
	if loader == nil {
		loader = c.loader
	}
	e := c.getEntry(key, loader)
	return e.getOrLoad(c)
}

func (c *LoadableLRUCache[K, V]) Reload(key K, reloader Reloader[K, V]) (V, error) {
	var current V
	c.mu.Lock()
	e, ok := c.data.Get(key)
	if ok {
		current = e.(*entry[K, V]).value
		c.data.Remove(key)
	}
	e = newEntry[K, V](key, func(key K) (V, error) {
		return reloader(key, current)
	})
	c.data.Add(key, e)
	c.mu.Unlock()
	return e.(*entry[K, V]).getOrLoad(c)
}

func (c *LoadableLRUCache[K, V]) Has(key K) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	_, ok := c.data.Get(key)
	return ok
}

func (c *LoadableLRUCache[K, V]) Set(key K, value V) bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	if _, ok := c.data.Get(key); !ok {
		e := &entry[K, V]{
			key:   key,
			value: value,
		}
		e.status.Store(active)
		c.data.Add(key, e)
		return true
	}
	return false
}

// Remove deletes the cached value associated with the key from the cache.
func (c *LoadableLRUCache[K, V]) Remove(key K) {
	c.mu.Lock()
	c.data.Remove(key)
	c.mu.Unlock()
}

// RemoveOldest deletes the least-recently-used(LRU) value from the cache.
func (c *LoadableLRUCache[K, V]) RemoveOldest() {
	c.mu.Lock()
	c.data.RemoveOldest()
	c.mu.Unlock()
}

// RemoveOldestN deletes the n least-recently-used values from the cache.
func (c *LoadableLRUCache[K, V]) RemoveOldestN(n int) {
	c.mu.Lock()
	for i := 0; i < n; i++ {
		c.data.RemoveOldest()
	}
	c.mu.Unlock()
}

// Clear deletes all values from the cache.
func (c *LoadableLRUCache[K, V]) Clear() {
	c.mu.Lock()
	c.data.Clear()
	c.mu.Unlock()
}

// Retrieve or create entry instance. Use double reference check
// to handle concurrent access.
func (c *LoadableLRUCache[K, V]) getEntry(key K, loader Loader[K, V]) *entry[K, V] {
	c.mu.RLock()
	e, ok := c.data.Get(key)
	if !ok {
		c.mu.RUnlock()
		c.mu.Lock()
		e, ok = c.data.Get(key)
		if !ok {
			if loader == nil {
				loader = c.loader
			}
			e = newEntry[K, V](key, loader)
			c.data.Add(key, e)
		}
		c.mu.Unlock()
	} else {
		c.mu.RUnlock()
	}
	return e.(*entry[K, V])
}

// NewLoadableLRUCache creates a new LoadableLRUCache.
// The loader mustn't be nil.
func NewLoadableLRUCache[K any, V any](loader Loader[K, V], maxEntries int) *LoadableLRUCache[K, V] {
	return &LoadableLRUCache[K, V]{loader: loader, data: lru.New(maxEntries)}
}

// // NewLoadableLRUCacheWithOnEvicted creates a new LoadableLRUCache.
// // The loader mustn't be nil.
// //
// // The onEvicted callback will be called after the key and value
// // being deleted, manually or automatically.
// func NewLoadableLRUCacheWithOnEvicted[K any, V any](loader Loader[K, V], maxEntries int, onEvicted func(K, V)) *LoadableLRUCache[K, V] {
// 	return &LoadableLRUCache[K, V]{loader: loader, data: &lru.Cache{MaxEntries: maxEntries, OnEvicted: onEntryEvicted(onEvicted)}}
// }

// func onEntryEvicted[K any, V any](onEvicted func(K, V)) func(K, interface{}) {
// 	return func(key K, value interface{}) {
// 		e := value.(*entry[K, V])
// 		if e.status.Load() == active {
// 			onEvicted(key, e.value)
// 		}
// 	}
// }
