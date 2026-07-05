package sdk

import (
	"github.com/thinkbattleground/cce/core/model"
	"github.com/thinkbattleground/cce/shared/protocol/v1/ucm"
)

// ConvertUCMToDomain converts protobuf UCM representations to domain model symbols and relationships.
func ConvertUCMToDomain(protoPayload *ucm.UniversalCodePayload) ([]model.Symbol, []model.Relationship) {
	var symbols []model.Symbol
	var relations []model.Relationship

	for _, unit := range protoPayload.Units {
		sym := model.Symbol{
			ID:                 unit.Id,
			RepoID:             protoPayload.RepositoryId,
			Name:               unit.Name,
			FullyQualifiedName: unit.FullyQualifiedName,
			Kind:               convertKind(unit.Kind),
			Signature:          unit.Signature,
			Documentation:      unit.Documentation,
			Properties:         unit.Properties,
		}
		if unit.Location != nil {
			sym.Location = model.Location{
				FilePath:    unit.Location.FilePath,
				StartLine:   int(unit.Location.StartLine),
				StartColumn: int(unit.Location.StartColumn),
				EndLine:     int(unit.Location.EndLine),
				EndColumn:   int(unit.Location.EndColumn),
			}
		}
		symbols = append(symbols, sym)
	}

	for _, rel := range protoPayload.Relationships {
		r := model.Relationship{
			FromID: rel.FromId,
			ToID:   rel.ToId,
			Type:   convertRelationType(rel.Type),
		}
		if rel.Location != nil {
			r.Location = model.Location{
				FilePath:    rel.Location.FilePath,
				StartLine:   int(rel.Location.StartLine),
				StartColumn: int(rel.Location.StartColumn),
				EndLine:     int(rel.Location.EndLine),
				EndColumn:   int(rel.Location.EndColumn),
			}
		}
		relations = append(relations, r)
	}

	return symbols, relations
}

func convertKind(k ucm.SymbolKind) model.SymbolKind {
	switch k {
	case ucm.SymbolKind_SYMBOL_KIND_MODULE:
		return model.SymbolKindModule
	case ucm.SymbolKind_SYMBOL_KIND_PACKAGE:
		return model.SymbolKindPackage
	case ucm.SymbolKind_SYMBOL_KIND_CLASS:
		return model.SymbolKindClass
	case ucm.SymbolKind_SYMBOL_KIND_STRUCT:
		return model.SymbolKindStruct
	case ucm.SymbolKind_SYMBOL_KIND_INTERFACE:
		return model.SymbolKindInterface
	case ucm.SymbolKind_SYMBOL_KIND_FUNCTION:
		return model.SymbolKindFunction
	case ucm.SymbolKind_SYMBOL_KIND_METHOD:
		return model.SymbolKindMethod
	case ucm.SymbolKind_SYMBOL_KIND_VARIABLE:
		return model.SymbolKindVariable
	case ucm.SymbolKind_SYMBOL_KIND_ANNOTATION:
		return model.SymbolKindAnnotation
	default:
		return model.SymbolKindUnspecified
	}
}

func convertRelationType(t ucm.RelationType) model.RelationType {
	switch t {
	case ucm.RelationType_RELATION_TYPE_CONTAINS:
		return model.RelationTypeContains
	case ucm.RelationType_RELATION_TYPE_CALLS:
		return model.RelationTypeCalls
	case ucm.RelationType_RELATION_TYPE_IMPLEMENTS:
		return model.RelationTypeImplements
	case ucm.RelationType_RELATION_TYPE_REFERENCES:
		return model.RelationTypeReferences
	case ucm.RelationType_RELATION_TYPE_IMPORTS:
		return model.RelationTypeImports
	default:
		return model.RelationTypeUnspecified
	}
}
