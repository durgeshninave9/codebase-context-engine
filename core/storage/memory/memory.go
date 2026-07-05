package memory

import (
	"context"
	"errors"
	"strings"
	"sync"

	"github.com/thinkbattleground/cce/core/model"
)

type MemoryStorage struct {
	mu           sync.RWMutex
	repositories map[string]model.Repository
	symbols      map[string]model.Symbol
	relations    []model.Relationship
}

func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		repositories: make(map[string]model.Repository),
		symbols:      make(map[string]model.Symbol),
		relations:    []model.Relationship{},
	}
}

func (m *MemoryStorage) Initialize(ctx context.Context) error {
	return nil
}

func (m *MemoryStorage) SaveRepository(ctx context.Context, repo model.Repository) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.repositories[repo.ID] = repo
	return nil
}

func (m *MemoryStorage) SaveSymbols(ctx context.Context, repoID string, symbols []model.Symbol, relations []model.Relationship) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	for _, sym := range symbols {
		m.symbols[sym.ID] = sym
	}
	m.relations = append(m.relations, relations...)
	return nil
}

func (m *MemoryStorage) SearchSymbols(ctx context.Context, query string, kind model.SymbolKind) ([]model.Symbol, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var results []model.Symbol
	for _, sym := range m.symbols {
		nameMatches := strings.Contains(strings.ToLower(sym.Name), strings.ToLower(query))
		kindMatches := kind == model.SymbolKindUnspecified || sym.Kind == kind

		if nameMatches && kindMatches {
			results = append(results, sym)
		}
	}
	return results, nil
}

func (m *MemoryStorage) GetSymbol(ctx context.Context, id string) (model.Symbol, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	sym, ok := m.symbols[id]
	if !ok {
		return model.Symbol{}, errors.New("symbol not found")
	}
	return sym, nil
}

func (m *MemoryStorage) GetSymbolByName(ctx context.Context, name string) (model.Symbol, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for _, sym := range m.symbols {
		if sym.Name == name {
			return sym, nil
		}
	}
	return model.Symbol{}, errors.New("symbol not found")
}

func (m *MemoryStorage) GetCallers(ctx context.Context, symbolID string) ([]model.Symbol, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var results []model.Symbol
	for _, rel := range m.relations {
		if rel.ToID == symbolID && rel.Type == model.RelationTypeCalls {
			if sym, ok := m.symbols[rel.FromID]; ok {
				results = append(results, sym)
			}
		}
	}
	return results, nil
}

func (m *MemoryStorage) GetCallees(ctx context.Context, symbolID string) ([]model.Symbol, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var results []model.Symbol
	for _, rel := range m.relations {
		if rel.FromID == symbolID && rel.Type == model.RelationTypeCalls {
			if sym, ok := m.symbols[rel.ToID]; ok {
				results = append(results, sym)
			}
		}
	}
	return results, nil
}

func (m *MemoryStorage) GetRelationships(ctx context.Context, symbolID string) ([]model.Relationship, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var results []model.Relationship
	for _, rel := range m.relations {
		if rel.FromID == symbolID || rel.ToID == symbolID {
			results = append(results, rel)
		}
	}
	return results, nil
}

func (m *MemoryStorage) Close() error {
	return nil
}
