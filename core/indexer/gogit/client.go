package gogit

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/thinkbattleground/cce/core/indexer"
)

type GoGitClient struct{}

func NewGoGitClient() *GoGitClient {
	return &GoGitClient{}
}

func (c *GoGitClient) Clone(ctx context.Context, url, localPath, branch string) (indexer.GitRepository, error) {
	slog.Info("cloning git repository", "url", url, "path", localPath, "branch", branch)

	cloneOpts := &git.CloneOptions{
		URL:           url,
		ReferenceName: plumbing.NewBranchReferenceName(branch),
		SingleBranch:  true,
		Progress:      nil,
	}

	repo, err := git.PlainCloneContext(ctx, localPath, false, cloneOpts)
	if err != nil {
		return nil, indexer.NewDomainError(
			indexer.CodeGitOperationFailed,
			fmt.Sprintf("failed to clone repository to %s", localPath),
			err,
		)
	}

	return NewGoGitRepository(repo, url, branch), nil
}

func (c *GoGitClient) Open(ctx context.Context, localPath string) (indexer.GitRepository, error) {
	slog.Info("opening local git repository", "path", localPath)

	repo, err := git.PlainOpen(localPath)
	if err != nil {
		if err == git.ErrRepositoryNotExists {
			return nil, indexer.NewDomainError(
				indexer.CodeRepositoryNotFound,
				fmt.Sprintf("no git repository found at %s", localPath),
				err,
			)
		}
		return nil, indexer.NewDomainError(
			indexer.CodeGitOperationFailed,
			fmt.Sprintf("failed to open repository at %s", localPath),
			err,
		)
	}

	// Fetch current branch reference if possible
	branch := "main"
	headRef, err := repo.Head()
	if err == nil && headRef.Name().IsBranch() {
		branch = headRef.Name().Short()
	}

	// Fetch origin URL
	remoteURL := ""
	remotes, err := repo.Remotes()
	if err == nil && len(remotes) > 0 {
		remoteURL = remotes[0].Config().URLs[0]
	}

	return NewGoGitRepository(repo, remoteURL, branch), nil
}
