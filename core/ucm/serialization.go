package ucm

import (
	"encoding/json"
	"fmt"

	"github.com/thinkbattleground/cce/core/model"
	pb "github.com/thinkbattleground/cce/shared/protocol/v1/ucm"
	"github.com/golang/protobuf/proto"
)

const ModelVersion = "v1"

// Envelope wraps serialized JSON payload to include schema versioning.
type Envelope struct {
	Version string          `json:"version"`
	Payload json.RawMessage `json:"payload"`
}

// ConvertToProto translates domain models to a protobuf UCM representation.
func ConvertToProto(repoID string, commitSha string, symbols []model.Symbol, relations []model.Relationship) *pb.UniversalCodePayload {
	var units []*pb.CodeUnit
	for _, sym := range symbols {
		unit := &pb.CodeUnit{
			Id:                 sym.ID,
			Kind:               convertKindToProto(sym.Kind),
			Name:               sym.Name,
			FullyQualifiedName: sym.FullyQualifiedName,
			Signature:          sym.Signature,
			Documentation:      sym.Documentation,
			Properties:         sym.Properties,
			Location: &pb.Location{
				FilePath:    sym.Location.FilePath,
				StartLine:   int32(sym.Location.StartLine),
				StartColumn: int32(sym.Location.StartColumn),
				EndLine:     int32(sym.Location.EndLine),
				EndColumn:   int32(sym.Location.EndColumn),
			},
		}
		units = append(units, unit)
	}

	var pbRelations []*pb.Relationship
	for _, rel := range relations {
		r := &pb.Relationship{
			FromId: rel.FromID,
			ToId:   rel.ToID,
			Type:   convertRelationTypeToProto(rel.Type),
			Location: &pb.Location{
				FilePath:    rel.Location.FilePath,
				StartLine:   int32(rel.Location.StartLine),
				StartColumn: int32(rel.Location.StartColumn),
				EndLine:     int32(rel.Location.EndLine),
				EndColumn:   int32(rel.Location.EndColumn),
			},
		}
		pbRelations = append(pbRelations, r)
	}

	return &pb.UniversalCodePayload{
		RepositoryId:  repoID,
		CommitSha:     commitSha,
		Units:         units,
		Relationships: pbRelations,
	}
}

// ConvertToDomain translates a protobuf UCM representation back to domain model symbols and relationships.
func ConvertToDomain(payload *pb.UniversalCodePayload) ([]model.Symbol, []model.Relationship) {
	var symbols []model.Symbol
	var relations []model.Relationship

	for _, unit := range payload.Units {
		sym := model.Symbol{
			ID:                 unit.Id,
			RepoID:             payload.RepositoryId,
			Name:               unit.Name,
			FullyQualifiedName: unit.FullyQualifiedName,
			Kind:               convertKindToDomain(unit.Kind),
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

	for _, rel := range payload.Relationships {
		r := model.Relationship{
			FromID: rel.FromId,
			ToID:   rel.ToId,
			Type:   convertRelationTypeToDomain(rel.Type),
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

// SerializeJSON marshals the UCM protobuf payload to a JSON envelope byte string.
func SerializeJSON(payload *pb.UniversalCodePayload) ([]byte, error) {
	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %w", err)
	}

	envelope := Envelope{
		Version: ModelVersion,
		Payload: payloadBytes,
	}

	return json.Marshal(envelope)
}

// DeserializeJSON unmarshals a JSON envelope byte string back into a UCM protobuf payload, validating the model version.
func DeserializeJSON(data []byte) (*pb.UniversalCodePayload, error) {
	var env Envelope
	err := json.Unmarshal(data, &env)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal UCM envelope: %w", err)
	}

	if env.Version != ModelVersion {
		return nil, fmt.Errorf("unsupported model version: found %s, expected %s", env.Version, ModelVersion)
	}

	var payload pb.UniversalCodePayload
	err = json.Unmarshal(env.Payload, &payload)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal payload from UCM envelope: %w", err)
	}

	return &payload, nil
}

// SerializeProto serializes the UCM protobuf payload to binary bytes.
func SerializeProto(payload *pb.UniversalCodePayload) ([]byte, error) {
	return proto.Marshal(payload)
}

// DeserializeProto deserializes binary bytes back into a UCM protobuf payload.
func DeserializeProto(data []byte) (*pb.UniversalCodePayload, error) {
	var payload pb.UniversalCodePayload
	err := proto.Unmarshal(data, &payload)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal protobuf: %w", err)
	}
	return &payload, nil
}

func convertKindToProto(k model.SymbolKind) pb.SymbolKind {
	switch k {
	case model.SymbolKindModule:
		return pb.SymbolKind_SYMBOL_KIND_MODULE
	case model.SymbolKindPackage:
		return pb.SymbolKind_SYMBOL_KIND_PACKAGE
	case model.SymbolKindClass:
		return pb.SymbolKind_SYMBOL_KIND_CLASS
	case model.SymbolKindStruct:
		return pb.SymbolKind_SYMBOL_KIND_STRUCT
	case model.SymbolKindInterface:
		return pb.SymbolKind_SYMBOL_KIND_INTERFACE
	case model.SymbolKindFunction:
		return pb.SymbolKind_SYMBOL_KIND_FUNCTION
	case model.SymbolKindMethod:
		return pb.SymbolKind_SYMBOL_KIND_METHOD
	case model.SymbolKindVariable:
		return pb.SymbolKind_SYMBOL_KIND_VARIABLE
	case model.SymbolKindAnnotation:
		return pb.SymbolKind_SYMBOL_KIND_ANNOTATION
	default:
		return pb.SymbolKind_SYMBOL_KIND_UNSPECIFIED
	}
}

func convertKindToDomain(k pb.SymbolKind) model.SymbolKind {
	switch k {
	case pb.SymbolKind_SYMBOL_KIND_MODULE:
		return model.SymbolKindModule
	case pb.SymbolKind_SYMBOL_KIND_PACKAGE:
		return model.SymbolKindPackage
	case pb.SymbolKind_SYMBOL_KIND_CLASS:
		return model.SymbolKindClass
	case pb.SymbolKind_SYMBOL_KIND_STRUCT:
		return model.SymbolKindStruct
	case pb.SymbolKind_SYMBOL_KIND_INTERFACE:
		return model.SymbolKindInterface
	case pb.SymbolKind_SYMBOL_KIND_FUNCTION:
		return model.SymbolKindFunction
	case pb.SymbolKind_SYMBOL_KIND_METHOD:
		return model.SymbolKindMethod
	case pb.SymbolKind_SYMBOL_KIND_VARIABLE:
		return model.SymbolKindVariable
	case pb.SymbolKind_SYMBOL_KIND_ANNOTATION:
		return model.SymbolKindAnnotation
	default:
		return model.SymbolKindUnspecified
	}
}

func convertRelationTypeToProto(t model.RelationType) pb.RelationType {
	switch t {
	case model.RelationTypeContains:
		return pb.RelationType_RELATION_TYPE_CONTAINS
	case model.RelationTypeCalls:
		return pb.RelationType_RELATION_TYPE_CALLS
	case model.RelationTypeImplements:
		return pb.RelationType_RELATION_TYPE_IMPLEMENTS
	case model.RelationTypeReferences:
		return pb.RelationType_RELATION_TYPE_REFERENCES
	case model.RelationTypeImports:
		return pb.RelationType_RELATION_TYPE_IMPORTS
	default:
		return pb.RelationType_RELATION_TYPE_UNSPECIFIED
	}
}

func convertRelationTypeToDomain(t pb.RelationType) model.RelationType {
	switch t {
	case pb.RelationType_RELATION_TYPE_CONTAINS:
		return model.RelationTypeContains
	case pb.RelationType_RELATION_TYPE_CALLS:
		return model.RelationTypeCalls
	case pb.RelationType_RELATION_TYPE_IMPLEMENTS:
		return model.RelationTypeImplements
	case pb.RelationType_RELATION_TYPE_REFERENCES:
		return model.RelationTypeReferences
	case pb.RelationType_RELATION_TYPE_IMPORTS:
		return model.RelationTypeImports
	default:
		return model.RelationTypeUnspecified
	}
}
