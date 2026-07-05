package postgres

import (
	"context"
	"errors"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/thinkbattleground/cce/core/model"
)

type PostgresStorage struct {
	conn *pgx.Conn
}

func NewPostgresStorage(connStr string) (*PostgresStorage, error) {
	// For skeleton MVP, we just verify structure compiles
	return &PostgresStorage{}, nil
}

func (p *PostgresStorage) Initialize(ctx context.Context) error {
	slog.Info("initializing postgres storage (MVP placeholder)")
	return nil
}

func (p *PostgresStorage) SaveRepository(ctx context.Context, repo model.Repository) error {
	return nil
}

func (p *PostgresStorage) SaveSymbols(ctx context.Context, repoID string, symbols []model.Symbol, relations []model.Relationship) error {
	return nil
}

func (p *PostgresStorage) SearchSymbols(ctx context.Context, query string, kind model.SymbolKind) ([]model.Symbol, error) {
	return nil, nil
}

func (p *PostgresStorage) GetSymbol(ctx context.Context, id string) (model.Symbol, error) {
	return model.Symbol{}, errors.New("not implemented")
}

func (p *PostgresStorage) GetSymbolByName(ctx context.Context, name string) (model.Symbol, error) {
	return model.Symbol{}, errors.New("not implemented")
}

func (p *PostgresStorage) GetCallers(ctx context.Context, symbolID string) ([]model.Symbol, error) {
	return nil, nil
}

func (p *PostgresStorage) GetCallees(ctx context.Context, symbolID string) ([]model.Symbol, error) {
	return nil, nil
}

func (p *PostgresStorage) GetRelationships(ctx context.Context, symbolID string) ([]model.Relationship, error) {
	return nil, nil
}

func (p *PostgresStorage) Close() error {
	if p.conn != nil {
		return p.conn.Close(context.Background())
	}
	return nil
}
