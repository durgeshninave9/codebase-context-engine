package builder

import (
	"context"
	"log/slog"

	"github.com/thinkbattleground/cce/core/model"
)

type RelationshipBuilder struct{}

func NewRelationshipBuilder() *RelationshipBuilder {
	return &RelationshipBuilder{}
}

// CompileRelationships analyzes extracted symbols and builds structural edges.
func (b *RelationshipBuilder) CompileRelationships(ctx context.Context, symbols []model.Symbol, rawRelations []model.Relationship) ([]model.Relationship, error) {
	slog.Info("compiling relationships", "symbols", len(symbols), "raw_relations", len(rawRelations))

	// In the MVP skeleton, we return the relationships.
	// We can add mock relationships for structural verification if needed:
	compiled := append([]model.Relationship{}, rawRelations...)
	if len(symbols) > 1 {
		slog.Debug("adding caller-callee link for symbols")
		compiled = append(compiled, model.Relationship{
			FromID: symbols[0].ID,
			ToID:   symbols[1].ID,
			Type:   model.RelationTypeCalls,
		})
	}

	return compiled, nil
}
