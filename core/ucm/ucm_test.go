package ucm_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/thinkbattleground/cce/core/model"
	"github.com/thinkbattleground/cce/core/ucm"
)

func TestGenerateSymbolID(t *testing.T) {
	id1 := ucm.GenerateSymbolID("repo1", "file.go", "hello.World", "FUNCTION")
	id2 := ucm.GenerateSymbolID("repo1", "file.go", "hello.World", "FUNCTION")
	id3 := ucm.GenerateSymbolID("repo1", "file.go", "hello.World2", "FUNCTION")

	// Must be deterministic (same input produces same output)
	assert.Equal(t, id1, id2)

	// Must be unique (different inputs produce different outputs)
	assert.NotEqual(t, id1, id3)
}

func TestValidateSymbol(t *testing.T) {
	// Valid symbol
	validSym := model.Symbol{
		ID:                 "some-id",
		RepoID:             "my-repo",
		Name:               "MyFunc",
		FullyQualifiedName: "pkg.MyFunc",
		Kind:               model.SymbolKindFunction,
		Location: model.Location{
			FilePath:  "main.go",
			StartLine: 10,
			EndLine:   20,
		},
	}
	assert.NoError(t, ucm.ValidateSymbol(validSym))

	// Invalid empty ID
	invalidSym := validSym
	invalidSym.ID = ""
	assert.Error(t, ucm.ValidateSymbol(invalidSym))

	// Invalid line bounds
	invalidSym2 := validSym
	invalidSym2.Location.StartLine = 30
	invalidSym2.Location.EndLine = 20
	assert.Error(t, ucm.ValidateSymbol(invalidSym2))
}

func TestValidateRelationship(t *testing.T) {
	validRel := model.Relationship{
		FromID: "id-1",
		ToID:   "id-2",
		Type:   model.RelationTypeCalls,
	}
	assert.NoError(t, ucm.ValidateRelationship(validRel))

	invalidRel := validRel
	invalidRel.Type = model.RelationTypeUnspecified
	assert.Error(t, ucm.ValidateRelationship(invalidRel))
}

func TestSerializationJSONLoop(t *testing.T) {
	symbols := []model.Symbol{
		{
			ID:                 "id-1",
			RepoID:             "repo-1",
			Name:               "TestFunc",
			FullyQualifiedName: "main.TestFunc",
			Kind:               model.SymbolKindFunction,
			Location: model.Location{
				FilePath:  "main.go",
				StartLine: 1,
				EndLine:   10,
			},
		},
	}

	relations := []model.Relationship{
		{
			FromID: "id-1",
			ToID:   "id-2",
			Type:   model.RelationTypeCalls,
		},
	}

	pbPayload := ucm.ConvertToProto("repo-1", "commit-sha", symbols, relations)

	// Serialize
	data, err := ucm.SerializeJSON(pbPayload)
	require.NoError(t, err)

	// Deserialize
	restoredPb, err := ucm.DeserializeJSON(data)
	require.NoError(t, err)

	// Verify values
	assert.Equal(t, pbPayload.RepositoryId, restoredPb.RepositoryId)
	assert.Equal(t, pbPayload.CommitSha, restoredPb.CommitSha)
	require.Len(t, restoredPb.Units, 1)
	assert.Equal(t, "TestFunc", restoredPb.Units[0].Name)
}

func TestSerializationProtoLoop(t *testing.T) {
	symbols := []model.Symbol{
		{
			ID:                 "id-1",
			RepoID:             "repo-1",
			Name:               "TestFunc",
			FullyQualifiedName: "main.TestFunc",
			Kind:               model.SymbolKindFunction,
			Location: model.Location{
				FilePath:  "main.go",
				StartLine: 1,
				EndLine:   10,
			},
		},
	}

	pbPayload := ucm.ConvertToProto("repo-1", "commit-sha", symbols, nil)

	// Serialize
	data, err := ucm.SerializeProto(pbPayload)
	require.NoError(t, err)

	// Deserialize
	restoredPb, err := ucm.DeserializeProto(data)
	require.NoError(t, err)

	assert.Equal(t, pbPayload.RepositoryId, restoredPb.RepositoryId)
	require.Len(t, restoredPb.Units, 1)
}
