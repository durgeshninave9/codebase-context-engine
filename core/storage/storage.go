package storage

import (
	"context"

	"github.com/thinkbattleground/cce/core/model"
)

// Storage defines the provider-agnostic contract for code knowledge storage.
type Storage interface {
	// Initialize prepares backend indices or schema structures.
	Initialize(ctx context.Context) error

	// SaveRepository registers a repo entity.
	SaveRepository(ctx context.Context, repo model.Repository) error

	// SaveSymbols commits extracted symbols and their relationships to the database.
	SaveSymbols(ctx context.Context, repoID string, symbols []model.Symbol, relations []model.Relationship) error

	// SearchSymbols searches symbols by query string and optional kind.
	SearchSymbols(ctx context.Context, query string, kind model.SymbolKind) ([]model.Symbol, error)

	// GetSymbol retrieves a symbol by its unique ID.
	GetSymbol(ctx context.Context, id string) (model.Symbol, error)

	// GetSymbolByName retrieves a symbol by its name.
	GetSymbolByName(ctx context.Context, name string) (model.Symbol, error)

	// GetCallers retrieves all symbols that reference/call the target symbol.
	GetCallers(ctx context.Context, symbolID string) ([]model.Symbol, error)

	// GetCallees retrieves all symbols called by the target symbol.
	GetCallees(ctx context.Context, symbolID string) ([]model.Symbol, error)

	// GetRelationships retrieves relationships where target is either source or destination.
	GetRelationships(ctx context.Context, symbolID string) ([]model.Relationship, error)

	// Close terminates any active backend database connections.
	Close() error
}
