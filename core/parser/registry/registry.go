package registry

import (
	"sync"

	"github.com/thinkbattleground/cce/core/parser/contracts"
)

type ParserRegistry struct {
	mu      sync.RWMutex
	parsers map[string]contracts.LanguageParserClient
}

func NewParserRegistry() *ParserRegistry {
	return &ParserRegistry{
		parsers: make(map[string]contracts.LanguageParserClient),
	}
}

func (r *ParserRegistry) Register(extension string, client contracts.LanguageParserClient) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.parsers[extension] = client
}

func (r *ParserRegistry) Get(extension string) (contracts.LanguageParserClient, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	client, ok := r.parsers[extension]
	return client, ok
}
