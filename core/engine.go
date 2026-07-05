package core

import (
	"context"
	"fmt"
	"log/slog"

	corectx "github.com/thinkbattleground/cce/core/context"
	"github.com/thinkbattleground/cce/core/context/assembler"
	"github.com/thinkbattleground/cce/core/graph/builder"
	"github.com/thinkbattleground/cce/core/indexer"
	"github.com/thinkbattleground/cce/core/indexer/gogit"
	"github.com/thinkbattleground/cce/core/model"
	"github.com/thinkbattleground/cce/core/parser"
	"github.com/thinkbattleground/cce/core/parser/registry"
	"github.com/thinkbattleground/cce/core/parser/sdk"
	"github.com/thinkbattleground/cce/core/storage"
)

type Engine struct {
	db      storage.Storage
	indexer *indexer.RepositoryIndexer
	parser  *parser.ParserOrchestrator
	builder *builder.RelationshipBuilder
	ctxEng  *corectx.ContextEngine
}

func NewEngine(db storage.Storage, reg *registry.ParserRegistry) *Engine {
	return &Engine{
		db:      db,
		indexer: indexer.NewRepositoryIndexer(gogit.NewGoGitClient()),
		parser:  parser.NewParserOrchestrator(reg),
		builder: builder.NewRelationshipBuilder(),
		ctxEng:  corectx.NewContextEngine(db),
	}
}

// IndexRepository walks directories, parses files, compiles edges, and commits symbols.
func (e *Engine) IndexRepository(ctx context.Context, repoPath string) error {
	slog.Info("starting synchronous workspace ingestion", "path", repoPath)

	// 1. Register repository
	repo := model.Repository{
		ID:   "local-workspace",
		Name: "local-workspace",
	}
	err := e.db.SaveRepository(ctx, repo)
	if err != nil {
		return fmt.Errorf("failed to register repository metadata: %w", err)
	}

	// 2. Crawl files
	files, err := e.indexer.IndexLocalDir(ctx, repoPath)
	if err != nil {
		return fmt.Errorf("indexing walk failed: %w", err)
	}

	var allSymbols []model.Symbol
	var allRelations []model.Relationship

	// 3. Coordinate parsing on registry clients
	for _, f := range files {
		resp, err := e.parser.ParseSourceFile(ctx, f.FilePath, f.Content)
		if err != nil {
			slog.Debug("skipping file (unregistered or failed parsing)", "path", f.FilePath, "error", err)
			continue
		}

		if resp != nil && resp.Payload != nil {
			symbols, relations := sdk.ConvertUCMToDomain(resp.Payload)
			allSymbols = append(allSymbols, symbols...)
			allRelations = append(allRelations, relations...)
		}
	}

	// 4. Compile and link graph relationships
	compiledRelations, err := e.builder.CompileRelationships(ctx, allSymbols, allRelations)
	if err != nil {
		return fmt.Errorf("failed to compile relationships: %w", err)
	}

	// 5. Commit to database
	err = e.db.SaveSymbols(ctx, repo.ID, allSymbols, compiledRelations)
	if err != nil {
		return fmt.Errorf("failed to save code models to store: %w", err)
	}

	slog.Info("repository indexing completed successfully", "total_symbols", len(allSymbols))
	return nil
}

func (e *Engine) Search(ctx context.Context, query string) ([]model.Symbol, error) {
	return e.db.SearchSymbols(ctx, query, model.SymbolKindUnspecified)
}

func (e *Engine) Callers(ctx context.Context, name string) ([]model.Symbol, error) {
	target, err := e.db.GetSymbolByName(ctx, name)
	if err != nil {
		return nil, err
	}
	return e.db.GetCallers(ctx, target.ID)
}

func (e *Engine) Callees(ctx context.Context, name string) ([]model.Symbol, error) {
	target, err := e.db.GetSymbolByName(ctx, name)
	if err != nil {
		return nil, err
	}
	return e.db.GetCallees(ctx, target.ID)
}

func (e *Engine) Context(ctx context.Context, name string) (*assembler.SymbolContext, error) {
	return e.ctxEng.CompileContext(ctx, name)
}
