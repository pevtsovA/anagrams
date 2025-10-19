package cache

import (
	"anagrams/internal/model"
	"sync"
)

type Cache struct {
	mu    sync.RWMutex
	store map[string]*model.AnagramTask
}

func NewCache() *Cache {
	return &Cache{
		store: make(map[string]*model.AnagramTask),
	}
}

func (c *Cache) Get(key string) (*model.AnagramTask, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	val, exists := c.store[key]
	return val, exists
}

func (c *Cache) Set(key string, value *model.AnagramTask) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.store[key] = value
}

func (c *Cache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.store = make(map[string]*model.AnagramTask)
}
