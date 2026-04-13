package cache

import (
	"time"

	gocache "github.com/patrickmn/go-cache"
)

type Cache struct {
	store *gocache.Cache
}

func New(defaultExpiration, cleanupInterval time.Duration) *Cache {
	return &Cache{
		store: gocache.New(defaultExpiration, cleanupInterval),
	}
}

func Set[T any](c *Cache, key string, value T) {
	c.store.SetDefault(key, value)
}

func Get[T any](c *Cache, key string) (T, bool) {
	val, found := c.store.Get(key)
	if !found {
		var zero T
		return zero, false
	}
	return val.(T), true
}

func (c *Cache) Delete(key string) {
	c.store.Delete(key)
}
