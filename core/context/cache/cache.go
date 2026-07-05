package cache

import (
	"sync"

	"github.com/thinkbattleground/cce/core/context/assembler"
)

type ContextCache struct {
	mu    sync.RWMutex
	cache map[string]*assembler.SymbolContext
}

func NewContextCache() *ContextCache {
	return &ContextCache{
		cache: make(map[string]*assembler.SymbolContext),
	}
}

func (c *ContextCache) Get(key string) (*assembler.SymbolContext, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	res, ok := c.cache[key]
	return res, ok
}

func (c *ContextCache) Set(key string, val *assembler.SymbolContext) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cache[key] = val
}

func (c *ContextCache) Flush() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cache = make(map[string]*assembler.SymbolContext)
}
