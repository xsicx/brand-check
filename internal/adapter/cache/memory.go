package cache

import (
	"fmt"
	"sync"
	"time"

	"github.com/xsicx/brandcheck/internal/domain"
)

type entry struct {
	result    domain.CheckResult
	expiresAt time.Time
}

type MemoryCache struct {
	mu      sync.RWMutex
	entries map[string]entry
	now     func() time.Time
}

func NewMemoryCache() *MemoryCache {
	return &MemoryCache{
		entries: make(map[string]entry),
		now:     time.Now,
	}
}

func key(platform, name string) string {
	return fmt.Sprintf("%s:%s", platform, name)
}

func (c *MemoryCache) Get(platform, name string) (domain.CheckResult, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	e, ok := c.entries[key(platform, name)]
	if !ok {
		return domain.CheckResult{}, false
	}

	if c.now().After(e.expiresAt) {
		return domain.CheckResult{}, false
	}

	return e.result, true
}

func (c *MemoryCache) Set(platform, name string, result domain.CheckResult, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.entries[key(platform, name)] = entry{
		result:    result,
		expiresAt: c.now().Add(ttl),
	}
}
