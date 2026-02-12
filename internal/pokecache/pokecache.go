package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	mutex     sync.Mutex
	Pokecache map[string]CacheEntry
	interval  time.Duration
}

type CacheEntry struct {
	CreatedAt time.Time
	Val       []byte
}

func NewCache(interval time.Duration) Cache {
	c := Cache{
		Pokecache: make(map[string]CacheEntry),
		interval: interval,
	}
	go c.reapLoop()
	return c
}

func (c Cache) Add(key string, val []byte) {
	c.mutex.Lock()

	entry := CacheEntry{
		CreatedAt: time.Now(),
		Val:       val,
	}
	c.Pokecache[key] = entry

	c.mutex.Unlock()
}

func (c Cache) Get(key string) (val []byte, result bool) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	if _, ok := c.Pokecache[key]; !ok {
		return nil, false
	}
	return c.Pokecache[key].Val, true
}

func (c Cache) reapLoop() {
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	for range ticker.C {
		c.mutex.Lock()
		for k, _ := range c.Pokecache {
			if time.Since(c.Pokecache[k].CreatedAt) > c.interval {
				delete(c.Pokecache, k)
			}
		}
		c.mutex.Unlock()
	}
}
