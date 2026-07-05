package indexer

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/thinkbattleground/cce/core/model"
)

type RepositoryIndexer struct {
	client GitClient
}

func NewRepositoryIndexer(client GitClient) *RepositoryIndexer {
	return &RepositoryIndexer{client: client}
}

// CalculateHash returns the SHA256 checksum of the given bytes.
func (i *RepositoryIndexer) CalculateHash(content []byte) string {
	hasher := sha256.New()
	hasher.Write(content)
	return hex.EncodeToString(hasher.Sum(nil))
}

// InitializeRepository opens or clones the target repository and checks out the desired branch.
func (i *RepositoryIndexer) InitializeRepository(ctx context.Context, url, localPath, branch string) (GitRepository, error) {
	slog.Info("initializing git repository", "url", url, "localPath", localPath, "branch", branch)

	var repo GitRepository
	var err error

	// Check if repository already exists locally
	gitDir := filepath.Join(localPath, ".git")
	if _, errStat := os.Stat(gitDir); errStat == nil {
		slog.Info("git repository already exists locally, opening it")
		repo, err = i.client.Open(ctx, localPath)
		if err != nil {
			return nil, fmt.Errorf("failed to open local repository: %w", err)
		}

		err = repo.Checkout(ctx, branch)
		if err != nil {
			slog.Warn("checkout branch failed, attempting pull first", "branch", branch, "error", err)
		}

		err = repo.Pull(ctx)
		if err != nil {
			slog.Warn("pulling latest changes failed", "error", err)
		}
	} else {
		slog.Info("cloning remote repository")
		repo, err = i.client.Clone(ctx, url, localPath, branch)
		if err != nil {
			return nil, fmt.Errorf("failed to clone repository: %w", err)
		}
	}

	return repo, nil
}

// BuildChangeSet maps diffs between two commits into a domain model.ChangeSet.
func (i *RepositoryIndexer) BuildChangeSet(ctx context.Context, repo GitRepository, fromHash, toHash string) (model.ChangeSet, error) {
	return repo.CompareCommits(ctx, fromHash, toHash)
}
