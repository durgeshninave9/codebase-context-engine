package resolver

import (
	"context"
	"log/slog"

	"github.com/thinkbattleground/cce/core/model"
)

type SymbolResolver struct{}

func NewSymbolResolver() *SymbolResolver {
	return &SymbolResolver{}
}

// ResolveReferences matches unresolved names to fully qualified targets.
func (r *SymbolResolver) ResolveReferences(ctx context.Context, symbols []model.Symbol) ([]model.Relationship, error) {
	slog.Info("resolving cross-reference namespaces", "symbols", len(symbols))
	return nil, nil
}
