package ucm

import (
	"errors"
	"fmt"

	"github.com/thinkbattleground/cce/core/model"
)

// ValidateSymbol checks the structural integrity of a code unit symbol.
func ValidateSymbol(sym model.Symbol) error {
	if sym.ID == "" {
		return errors.New("symbol ID is required")
	}
	if sym.Name == "" {
		return errors.New("symbol name cannot be empty")
	}
	if sym.FullyQualifiedName == "" {
		return errors.New("symbol fully qualified name cannot be empty")
	}
	if sym.RepoID == "" {
		return errors.New("symbol repo ID is required")
	}
	if sym.Kind == model.SymbolKindUnspecified {
		return errors.New("symbol kind must be specified")
	}

	// Validate location boundaries
	loc := sym.Location
	if loc.FilePath == "" {
		return errors.New("symbol file path is required")
	}
	if loc.StartLine < 1 || loc.EndLine < 1 {
		return fmt.Errorf("invalid line numbers: start_line=%d, end_line=%d", loc.StartLine, loc.EndLine)
	}
	if loc.StartLine > loc.EndLine {
		return fmt.Errorf("start line (%d) cannot be greater than end line (%d)", loc.StartLine, loc.EndLine)
	}

	return nil
}

// ValidateRelationship checks the structural integrity of a dependency relationship.
func ValidateRelationship(rel model.Relationship) error {
	if rel.FromID == "" {
		return errors.New("relationship from_id is required")
	}
	if rel.ToID == "" {
		return errors.New("relationship to_id is required")
	}
	if rel.Type == model.RelationTypeUnspecified {
		return errors.New("relationship type must be specified")
	}

	// If location details are defined, assert boundary correctness
	loc := rel.Location
	if loc.FilePath != "" {
		if loc.StartLine < 1 || loc.EndLine < 1 {
			return fmt.Errorf("invalid line numbers in relationship: start_line=%d, end_line=%d", loc.StartLine, loc.EndLine)
		}
		if loc.StartLine > loc.EndLine {
			return fmt.Errorf("relationship start line (%d) cannot exceed end line (%d)", loc.StartLine, loc.EndLine)
		}
	}

	return nil
}

// ValidateFile checks the file integrity constraints.
func ValidateFile(f model.File) error {
	if f.Path == "" {
		return errors.New("file path cannot be empty")
	}
	if f.ContentHash == "" {
		return errors.New("file content hash is required")
	}
	return nil
}
