package cache

import (
	"fmt"
	"time"

	lru "github.com/hashicorp/golang-lru/v2"
)

type entry[V any] struct {
	value     V
	expiresAt time.Time
}

type LRU[K comparable, V any] struct {
	cache *lru.Cache[K, entry[V]]
	ttl   time.Duration
}

func NewLRU[K comparable, V any](capacity int, ttl time.Duration) (*LRU[K, V], error) {
	if capacity <= 0 {
		return nil, fmt.Errorf("cache capacity must be positive")
	}
	if ttl <= 0 {
		return nil, fmt.Errorf("cache TTL must be positive")
	}

	c, err := lru.New[K, entry[V]](capacity)
	if err != nil {
		return nil, fmt.Errorf("create LRU cache: %w", err)
	}

	return &LRU[K, V]{
		cache: c,
		ttl:   ttl,
	}, nil
}

func (c *LRU[K, V]) Get(key K) (V, bool) {
	item, ok := c.cache.Get(key)

	if !ok || !time.Now().Before(item.expiresAt) {
		var zero V
		return zero, false
	}

	return item.value, true
}

func (c *LRU[K, V]) Add(key K, value V) {
	c.cache.Add(key, entry[V]{
		value:     value,
		expiresAt: time.Now().Add(c.ttl),
	})
}

func (c *LRU[K, V]) Remove(key K) {
	c.cache.Remove(key)
}
