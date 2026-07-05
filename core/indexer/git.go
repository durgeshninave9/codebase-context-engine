package indexer

import (
	"context"

	"github.com/thinkbattleground/cce/core/model"
)

// GitClient defines the interface for provisioning Git repositories.
type GitClient interface {
	// Clone checks out a remote git repository to a local path.
	Clone(ctx context.Context, url, localPath, branch string) (GitRepository, error)

	// Open opens an existing git repository in a local path.
	Open(ctx context.Context, localPath string) (GitRepository, error)
}

// GitRepository defines operations on an opened or cloned git repository.
type GitRepository interface {
	// Pull fetches and merges the latest changes from origin.
	Pull(ctx context.Context) error

	// Checkout switches the repository state to the target branch or commit.
	Checkout(ctx context.Context, branchOrCommit string) error

	// GetMetadata returns Repository metadata info.
	GetMetadata(ctx context.Context) (model.Repository, error)

	// GetHEAD retrieves the latest commit info.
	GetHEAD(ctx context.Context) (model.Commit, error)

	// GetCommitHistory retrieves a list of past commits up to the limit.
	GetCommitHistory(ctx context.Context, limit int) ([]model.Commit, error)

	// CompareCommits diffs two commits and returns a ChangeSet.
	CompareCommits(ctx context.Context, fromHash, toHash string) (model.ChangeSet, error)

	// ReadFileAtCommit extracts file content bytes at a specific revision.
	ReadFileAtCommit(ctx context.Context, commitHash, filePath string) ([]byte, error)
}
