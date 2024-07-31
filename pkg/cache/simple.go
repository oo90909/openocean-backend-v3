package cache

import (
	"sync"
)

type LoadableSimpleCache[K comparable, V any] struct {
	mu     sync.RWMutex
	data   map[K]*entry[K, V]
	loader Loader[K, V]
}

// Get returns the value associated with the key if it exists,
// otherwise try to load/cache/return the value through the loading
// function provided when creating the instance of the implementation.
// The function will return the value if it's loaded successfully,
// or the nil value and an error if the value couldn't be loaded.
func (c *LoadableSimpleCache[K, V]) Get(key K) (V, error) {
	e := c.getEntry(key, c.loader)
	return e.getOrLoad(c)
}

func (c *LoadableSimpleCache[K, V]) GetOrLoad(key K, loader Loader[K, V]) (V, error) {
	if loader == nil {
		loader = c.loader
	}
	e := c.getEntry(key, loader)
	return e.getOrLoad(c)
}

func (c *LoadableSimpleCache[K, V]) Reload(key K, reloader Reloader[K, V]) (V, error) {
	c.mu.Lock()
	exist, ok := c.data[key]
	e := newEntry[K, V](key, func(key K) (V, error) {
		var current V
		if ok {
			current, _ = exist.getOrLoad(nil)
		}
		return reloader(key, current)
	})
	c.data[key] = e
	c.mu.Unlock()
	return e.getOrLoad(c)
}

func (c *LoadableSimpleCache[K, V]) Has(key K) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	_, ok := c.data[key]
	return ok
}

func (c *LoadableSimpleCache[K, V]) Set(key K, value V) bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	if _, ok := c.data[key]; !ok {
		e := &entry[K, V]{
			key:   key,
			value: value,
		}
		e.status.Store(active)
		c.data[key] = e
		return true
	}
	return false
}

// Remove deletes the cached value associated with the key from the cache.
func (c *LoadableSimpleCache[K, V]) Remove(key K) {
	c.mu.Lock()
	delete(c.data, key)
	c.mu.Unlock()
}

// Retrieve or create entry instance. Use double reference check
// to handle concurrent access.
func (c *LoadableSimpleCache[K, V]) getEntry(key K, loader Loader[K, V]) *entry[K, V] {
	c.mu.RLock()
	e, ok := c.data[key]
	if !ok {
		c.mu.RUnlock()
		c.mu.Lock()
		e, ok = c.data[key]
		if !ok {
			if loader == nil {
				loader = c.loader
			}
			e = newEntry[K, V](key, loader)
			c.data[key] = e
		}
		c.mu.Unlock()
	} else {
		c.mu.RUnlock()
	}
	return e
}

// NewLoadableSimpleCache creates a new LoadableLRUCache.
// The loader mustn't be nil.
func NewLoadableSimpleCache[K comparable, V any](loader Loader[K, V]) *LoadableSimpleCache[K, V] {
	return &LoadableSimpleCache[K, V]{loader: loader, data: make(map[K]*entry[K, V])}
}
