package repository

import (
	"context"

	"github.com/thinkbattleground/cce/core/model"
	"github.com/thinkbattleground/cce/core/storage"
)

// RepositoryService wraps Storage queries with repository-scoped domain helpers.
type RepositoryService struct {
	store storage.Storage
}

func NewRepositoryService(store storage.Storage) *RepositoryService {
	return &RepositoryService{store: store}
}

func (s *RepositoryService) RegisterRepository(ctx context.Context, repo model.Repository) error {
	return s.store.SaveRepository(ctx, repo)
}

func (s *RepositoryService) IndexRelease(ctx context.Context, repoID string, symbols []model.Symbol, relations []model.Relationship) error {
	return s.store.SaveSymbols(ctx, repoID, symbols, relations)
}
