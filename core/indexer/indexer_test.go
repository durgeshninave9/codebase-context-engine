package indexer_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/thinkbattleground/cce/core/indexer"
	"github.com/thinkbattleground/cce/core/indexer/gogit"
)

func createTempGitRepo(t *testing.T) (string, *git.Repository) {
	tmpDir, err := os.MkdirTemp("", "cce-test-git-*")
	require.NoError(t, err)

	repo, err := git.PlainInit(tmpDir, false)
	require.NoError(t, err)

	return tmpDir, repo
}

func commitFile(t *testing.T, repo *git.Repository, repoPath, filename, content, message string) string {
	w, err := repo.Worktree()
	require.NoError(t, err)

	filePath := filepath.Join(repoPath, filename)
	err = os.WriteFile(filePath, []byte(content), 0644)
	require.NoError(t, err)

	_, err = w.Add(filename)
	require.NoError(t, err)

	commit, err := w.Commit(message, &git.CommitOptions{
		Author: &object.Signature{
			Name:  "Test Author",
			Email: "test@example.com",
			When:  time.Now(),
		},
	})
	require.NoError(t, err)

	return commit.String()
}

func deleteFile(t *testing.T, repo *git.Repository, repoPath, filename, message string) string {
	w, err := repo.Worktree()
	require.NoError(t, err)

	_, err = w.Remove(filename)
	require.NoError(t, err)

	commit, err := w.Commit(message, &git.CommitOptions{
		Author: &object.Signature{
			Name:  "Test Author",
			Email: "test@example.com",
			When:  time.Now(),
		},
	})
	require.NoError(t, err)

	return commit.String()
}

func TestGoGitIntegration(t *testing.T) {
	repoPath, rawRepo := createTempGitRepo(t)
	defer os.RemoveAll(repoPath)

	ctx := context.Background()

	// 1. Commit first file
	c1 := commitFile(t, rawRepo, repoPath, "hello.go", "package hello\n", "Initial commit")

	// 2. Open repo via client
	client := gogit.NewGoGitClient()
	repo, err := client.Open(ctx, repoPath)
	require.NoError(t, err)

	// 3. Verify HEAD commit metadata
	head, err := repo.GetHEAD(ctx)
	require.NoError(t, err)
	assert.Equal(t, c1, head.Hash)
	assert.Contains(t, head.Author, "Test Author")
	assert.Contains(t, head.Message, "Initial commit")

	// 4. Commit second file (addition) and modify first
	commitFile(t, rawRepo, repoPath, "world.go", "package world\n", "Add world")
	c3 := commitFile(t, rawRepo, repoPath, "hello.go", "package hello\nimport \"fmt\"\n", "Modify hello")

	// 5. Compare commits c1 and c3
	cs, err := repo.CompareCommits(ctx, c1, c3)
	require.NoError(t, err)
	assert.Equal(t, c3, cs.CommitSHA)

	// Hello.go was modified, world.go was added
	assert.Contains(t, cs.FilesModified, "hello.go")
	assert.Contains(t, cs.FilesAdded, "world.go")
	assert.Empty(t, cs.FilesDeleted)

	// 6. Delete file
	c4 := deleteFile(t, rawRepo, repoPath, "world.go", "Delete world")
	cs2, err := repo.CompareCommits(ctx, c3, c4)
	require.NoError(t, err)
	assert.Contains(t, cs2.FilesDeleted, "world.go")

	// 7. Read file content at a specific commit
	content, err := repo.ReadFileAtCommit(ctx, c1, "hello.go")
	require.NoError(t, err)
	assert.Equal(t, "package hello\n", string(content))
}

func TestRepositoryIndexer_LocalDir(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "cce-test-localdir-*")
	require.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	err = os.WriteFile(filepath.Join(tmpDir, "main.go"), []byte("package main\n"), 0644)
	require.NoError(t, err)

	err = os.WriteFile(filepath.Join(tmpDir, "README.md"), []byte("# Title\n"), 0644)
	require.NoError(t, err)

	indexerSvc := indexer.NewRepositoryIndexer(nil)
	entries, err := indexerSvc.IndexLocalDir(context.Background(), tmpDir)
	require.NoError(t, err)

	// Should only scan Go files
	require.Len(t, entries, 1)
	assert.Equal(t, "main.go", entries[0].FilePath)
	assert.Equal(t, "package main\n", string(entries[0].Content))

	// Verify SHA256 hashing
	hash := indexerSvc.CalculateHash([]byte("package main\n"))
	assert.Equal(t, hash, entries[0].ContentHash)
}
