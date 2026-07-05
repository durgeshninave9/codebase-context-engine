package resolver

import (
	"context"

	"github.com/thinkbattleground/cce/core/model"
	"github.com/thinkbattleground/cce/core/storage"
)

type ContextResolver struct {
	store storage.Storage
}

func NewContextResolver(store storage.Storage) *ContextResolver {
	return &ContextResolver{store: store}
}

// ResolveNeighbors fetches all nodes and relationships immediately adjacent to the symbol.
func (r *ContextResolver) ResolveNeighbors(ctx context.Context, symbolID string) (model.Symbol, []model.Symbol, []model.Symbol, []model.Relationship, error) {
	target, err := r.store.GetSymbol(ctx, symbolID)
	if err != nil {
		return model.Symbol{}, nil, nil, nil, err
	}

	callers, err := r.store.GetCallers(ctx, symbolID)
	if err != nil {
		return model.Symbol{}, nil, nil, nil, err
	}

	callees, err := r.store.GetCallees(ctx, symbolID)
	if err != nil {
		return model.Symbol{}, nil, nil, nil, err
	}

	relations, err := r.store.GetRelationships(ctx, symbolID)
	if err != nil {
		return model.Symbol{}, nil, nil, nil, err
	}

	return target, callers, callees, relations, nil
}
