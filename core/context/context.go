package context

import (
	"context"
	"fmt"

	"github.com/thinkbattleground/cce/core/context/assembler"
	"github.com/thinkbattleground/cce/core/context/cache"
	"github.com/thinkbattleground/cce/core/context/resolver"
	"github.com/thinkbattleground/cce/core/storage"
)

type ContextEngine struct {
	resolver *resolver.ContextResolver
	cache    *cache.ContextCache
	store    storage.Storage
}

func NewContextEngine(store storage.Storage) *ContextEngine {
	return &ContextEngine{
		resolver: resolver.NewContextResolver(store),
		cache:    cache.NewContextCache(),
		store:    store,
	}
}

// CompileContext resolves structural code neighborhoods and returns the assembled SymbolContext.
func (e *ContextEngine) CompileContext(ctx context.Context, symbolName string) (*assembler.SymbolContext, error) {
	// 1. Check cache
	if cached, ok := e.cache.Get(symbolName); ok {
		return cached, nil
	}

	// 2. Lookup symbol ID from database
	targetSymbol, err := e.store.GetSymbolByName(ctx, symbolName)
	if err != nil {
		return nil, fmt.Errorf("failed to locate symbol '%s': %w", symbolName, err)
	}

	// 3. Resolve adjacent graph nodes and edges
	target, callers, callees, relations, err := e.resolver.ResolveNeighbors(ctx, targetSymbol.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve context neighbors: %w", err)
	}

	// 4. Assemble context payload
	sc := assembler.Assemble(target, callers, callees, relations)

	// 5. Store in cache
	e.cache.Set(symbolName, sc)

	return sc, nil
}
