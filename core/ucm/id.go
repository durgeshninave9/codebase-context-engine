package ucm

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

// GenerateSymbolID generates a stable, deterministic ID for a code symbol.
func GenerateSymbolID(repoID, filePath, fullyQualifiedName, kind string) string {
	hasher := sha256.New()
	// Delimit elements to avoid boundary collisions
	input := fmt.Sprintf("sym::%s::%s::%s::%s", repoID, filePath, fullyQualifiedName, kind)
	hasher.Write([]byte(input))
	return hex.EncodeToString(hasher.Sum(nil))
}

// GenerateRelationshipID generates a stable, deterministic ID for a graph edge.
func GenerateRelationshipID(fromID, toID, relType, filePath string, startLine, startColumn int) string {
	hasher := sha256.New()
	input := fmt.Sprintf("rel::%s::%s::%s::%s::%d::%d", fromID, toID, relType, filePath, startLine, startColumn)
	hasher.Write([]byte(input))
	return hex.EncodeToString(hasher.Sum(nil))
}
