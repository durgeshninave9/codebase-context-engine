package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"

	_ "github.com/glebarez/go-sqlite"
	"github.com/thinkbattleground/cce/core/model"
)

type SQLiteStorage struct {
	db *sql.DB
}

func NewSQLiteStorage(dbPath string) (*SQLiteStorage, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open sqlite: %w", err)
	}
	return &SQLiteStorage{db: db}, nil
}

func (s *SQLiteStorage) Initialize(ctx context.Context) error {
	slog.Info("initializing sqlite schemas")

	schema := `
	CREATE TABLE IF NOT EXISTS repositories (
		id TEXT PRIMARY KEY,
		name TEXT,
		clone_url TEXT,
		branch TEXT
	);

	CREATE TABLE IF NOT EXISTS nodes (
		id TEXT PRIMARY KEY,
		repo_id TEXT,
		file_path TEXT,
		name TEXT,
		fully_qualified_name TEXT,
		kind INTEGER,
		signature TEXT,
		documentation TEXT
	);

	CREATE TABLE IF NOT EXISTS edges (
		from_id TEXT,
		to_id TEXT,
		type INTEGER,
		file_path TEXT,
		start_line INTEGER,
		start_column INTEGER,
		end_line INTEGER,
		end_column INTEGER,
		PRIMARY KEY (from_id, to_id, type, start_line, start_column)
	);`

	_, err := s.db.ExecContext(ctx, schema)
	return err
}

func (s *SQLiteStorage) SaveRepository(ctx context.Context, repo model.Repository) error {
	slog.Info("saving repository metadata", "id", repo.ID, "name", repo.Name)
	_, err := s.db.ExecContext(ctx, `
		INSERT OR REPLACE INTO repositories (id, name, clone_url, branch)
		VALUES (?, ?, ?, ?)
	`, repo.ID, repo.Name, repo.CloneURL, repo.Branch)
	return err
}

func (s *SQLiteStorage) SaveSymbols(ctx context.Context, repoID string, symbols []model.Symbol, relations []model.Relationship) error {
	slog.Info("committing symbols to sqlite database", "repo", repoID, "symbols", len(symbols), "relations", len(relations))

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Insert symbols
	nodeStmt, err := tx.PrepareContext(ctx, `
		INSERT OR REPLACE INTO nodes (id, repo_id, file_path, name, fully_qualified_name, kind, signature, documentation)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return err
	}
	defer nodeStmt.Close()

	for _, sym := range symbols {
		_, err = nodeStmt.ExecContext(ctx,
			sym.ID,
			repoID,
			sym.Location.FilePath,
			sym.Name,
			sym.FullyQualifiedName,
			int(sym.Kind),
			sym.Signature,
			sym.Documentation,
		)
		if err != nil {
			return err
		}
	}

	// Insert edges
	edgeStmt, err := tx.PrepareContext(ctx, `
		INSERT OR REPLACE INTO edges (from_id, to_id, type, file_path, start_line, start_column, end_line, end_column)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return err
	}
	defer edgeStmt.Close()

	for _, rel := range relations {
		_, err = edgeStmt.ExecContext(ctx,
			rel.FromID,
			rel.ToID,
			int(rel.Type),
			rel.Location.FilePath,
			rel.Location.StartLine,
			rel.Location.StartColumn,
			rel.Location.EndLine,
			rel.Location.EndColumn,
		)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (s *SQLiteStorage) SearchSymbols(ctx context.Context, query string, kind model.SymbolKind) ([]model.Symbol, error) {
	slog.Info("searching symbols in sqlite", "query", query)

	var rows *sql.Rows
	var err error

	if kind == model.SymbolKindUnspecified {
		rows, err = s.db.QueryContext(ctx, `
			SELECT id, repo_id, file_path, name, fully_qualified_name, kind, signature, documentation
			FROM nodes WHERE name LIKE ?
		`, "%"+query+"%")
	} else {
		rows, err = s.db.QueryContext(ctx, `
			SELECT id, repo_id, file_path, name, fully_qualified_name, kind, signature, documentation
			FROM nodes WHERE name LIKE ? AND kind = ?
		`, "%"+query+"%", int(kind))
	}

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []model.Symbol
	for rows.Next() {
		var sym model.Symbol
		var kindInt int
		err = rows.Scan(&sym.ID, &sym.RepoID, &sym.Location.FilePath, &sym.Name, &sym.FullyQualifiedName, &kindInt, &sym.Signature, &sym.Documentation)
		if err != nil {
			return nil, err
		}
		sym.Kind = model.SymbolKind(kindInt)
		results = append(results, sym)
	}

	return results, nil
}

func (s *SQLiteStorage) GetSymbol(ctx context.Context, id string) (model.Symbol, error) {
	var sym model.Symbol
	var kindInt int
	err := s.db.QueryRowContext(ctx, `
		SELECT id, repo_id, file_path, name, fully_qualified_name, kind, signature, documentation
		FROM nodes WHERE id = ?
	`, id).Scan(&sym.ID, &sym.RepoID, &sym.Location.FilePath, &sym.Name, &sym.FullyQualifiedName, &kindInt, &sym.Signature, &sym.Documentation)
	if err != nil {
		return model.Symbol{}, err
	}
	sym.Kind = model.SymbolKind(kindInt)
	return sym, nil
}

func (s *SQLiteStorage) GetSymbolByName(ctx context.Context, name string) (model.Symbol, error) {
	var sym model.Symbol
	var kindInt int
	err := s.db.QueryRowContext(ctx, `
		SELECT id, repo_id, file_path, name, fully_qualified_name, kind, signature, documentation
		FROM nodes WHERE name = ?
	`, name).Scan(&sym.ID, &sym.RepoID, &sym.Location.FilePath, &sym.Name, &sym.FullyQualifiedName, &kindInt, &sym.Signature, &sym.Documentation)
	if err != nil {
		return model.Symbol{}, err
	}
	sym.Kind = model.SymbolKind(kindInt)
	return sym, nil
}

func (s *SQLiteStorage) GetCallers(ctx context.Context, symbolID string) ([]model.Symbol, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT n.id, n.repo_id, n.file_path, n.name, n.fully_qualified_name, n.kind, n.signature, n.documentation
		FROM nodes n
		JOIN edges e ON e.from_id = n.id
		WHERE e.to_id = ? AND e.type = ?
	`, symbolID, int(model.RelationTypeCalls))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []model.Symbol
	for rows.Next() {
		var sym model.Symbol
		var kindInt int
		err = rows.Scan(&sym.ID, &sym.RepoID, &sym.Location.FilePath, &sym.Name, &sym.FullyQualifiedName, &kindInt, &sym.Signature, &sym.Documentation)
		if err != nil {
			return nil, err
		}
		sym.Kind = model.SymbolKind(kindInt)
		results = append(results, sym)
	}
	return results, nil
}

func (s *SQLiteStorage) GetCallees(ctx context.Context, symbolID string) ([]model.Symbol, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT n.id, n.repo_id, n.file_path, n.name, n.fully_qualified_name, n.kind, n.signature, n.documentation
		FROM nodes n
		JOIN edges e ON e.to_id = n.id
		WHERE e.from_id = ? AND e.type = ?
	`, symbolID, int(model.RelationTypeCalls))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []model.Symbol
	for rows.Next() {
		var sym model.Symbol
		var kindInt int
		err = rows.Scan(&sym.ID, &sym.RepoID, &sym.Location.FilePath, &sym.Name, &sym.FullyQualifiedName, &kindInt, &sym.Signature, &sym.Documentation)
		if err != nil {
			return nil, err
		}
		sym.Kind = model.SymbolKind(kindInt)
		results = append(results, sym)
	}
	return results, nil
}

func (s *SQLiteStorage) GetRelationships(ctx context.Context, symbolID string) ([]model.Relationship, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT from_id, to_id, type, file_path, start_line, start_column, end_line, end_column
		FROM edges WHERE from_id = ? OR to_id = ?
	`, symbolID, symbolID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []model.Relationship
	for rows.Next() {
		var rel model.Relationship
		var typeInt int
		err = rows.Scan(&rel.FromID, &rel.ToID, &typeInt, &rel.Location.FilePath, &rel.Location.StartLine, &rel.Location.StartColumn, &rel.Location.EndLine, &rel.Location.EndColumn)
		if err != nil {
			return nil, err
		}
		rel.Type = model.RelationType(typeInt)
		results = append(results, rel)
	}
	return results, nil
}

func (s *SQLiteStorage) Close() error {
	if s.db != nil {
		return s.db.Close()
	}
	return nil
}
