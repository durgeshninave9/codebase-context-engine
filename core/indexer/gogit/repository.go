package gogit

import (
	"context"
	"fmt"
	"io"
	"log/slog"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/thinkbattleground/cce/core/indexer"
	"github.com/thinkbattleground/cce/core/model"
)

type GoGitRepository struct {
	repo      *git.Repository
	remoteURL string
	branch    string
}

func NewGoGitRepository(repo *git.Repository, remoteURL, branch string) *GoGitRepository {
	return &GoGitRepository{
		repo:      repo,
		remoteURL: remoteURL,
		branch:    branch,
	}
}

func (r *GoGitRepository) Pull(ctx context.Context) error {
	slog.Info("pulling latest changes from origin")

	w, err := r.repo.Worktree()
	if err != nil {
		return indexer.NewDomainError(indexer.CodeGitOperationFailed, "failed to get repo worktree", err)
	}

	pullOpts := &git.PullOptions{
		RemoteName:    "origin",
		ReferenceName: plumbing.NewBranchReferenceName(r.branch),
		SingleBranch:  true,
	}

	err = w.PullContext(ctx, pullOpts)
	if err != nil && err != git.NoErrAlreadyUpToDate {
		return indexer.NewDomainError(indexer.CodeGitOperationFailed, "pull failed", err)
	}

	return nil
}

func (r *GoGitRepository) Checkout(ctx context.Context, branchOrCommit string) error {
	slog.Info("checking out revision", "revision", branchOrCommit)

	w, err := r.repo.Worktree()
	if err != nil {
		return indexer.NewDomainError(indexer.CodeGitOperationFailed, "failed to get repo worktree", err)
	}

	// Try checking out by commit hash first, then fallback to branch
	hash := plumbing.NewHash(branchOrCommit)
	checkoutOpts := &git.CheckoutOptions{
		Force: true,
	}

	if hash.IsZero() {
		checkoutOpts.Branch = plumbing.NewBranchReferenceName(branchOrCommit)
	} else {
		checkoutOpts.Hash = hash
	}

	err = w.Checkout(checkoutOpts)
	if err != nil {
		return indexer.NewDomainError(indexer.CodeCheckoutFailed, fmt.Sprintf("failed to checkout %s", branchOrCommit), err)
	}

	return nil
}

func (r *GoGitRepository) GetMetadata(ctx context.Context) (model.Repository, error) {
	return model.Repository{
		ID:       r.remoteURL, // Using remote URL as unique ID
		Name:     r.remoteURL,
		CloneURL: r.remoteURL,
		Branch:   r.branch,
	}, nil
}

func (r *GoGitRepository) GetHEAD(ctx context.Context) (model.Commit, error) {
	ref, err := r.repo.Head()
	if err != nil {
		return model.Commit{}, indexer.NewDomainError(indexer.CodeCommitNotFound, "failed to get HEAD ref", err)
	}

	c, err := r.repo.CommitObject(ref.Hash())
	if err != nil {
		return model.Commit{}, indexer.NewDomainError(indexer.CodeCommitNotFound, "failed to get HEAD commit object", err)
	}

	return model.Commit{
		Hash:      c.Hash.String(),
		Author:    c.Author.String(),
		Message:   c.Message,
		Timestamp: c.Author.When.Unix(),
	}, nil
}

func (r *GoGitRepository) GetCommitHistory(ctx context.Context, limit int) ([]model.Commit, error) {
	ref, err := r.repo.Head()
	if err != nil {
		return nil, indexer.NewDomainError(indexer.CodeCommitNotFound, "failed to get HEAD ref", err)
	}

	cIter, err := r.repo.Log(&git.LogOptions{From: ref.Hash()})
	if err != nil {
		return nil, indexer.NewDomainError(indexer.CodeGitOperationFailed, "failed to fetch log history", err)
	}
	defer cIter.Close()

	var commits []model.Commit
	count := 0
	err = cIter.ForEach(func(c *object.Commit) error {
		if limit > 0 && count >= limit {
			return io.EOF
		}

		commits = append(commits, model.Commit{
			Hash:      c.Hash.String(),
			Author:    c.Author.String(),
			Message:   c.Message,
			Timestamp: c.Author.When.Unix(),
		})
		count++
		return nil
	})

	if err != nil && err != io.EOF {
		return nil, indexer.NewDomainError(indexer.CodeGitOperationFailed, "failed to iterate log", err)
	}

	return commits, nil
}

func (r *GoGitRepository) CompareCommits(ctx context.Context, fromHash, toHash string) (model.ChangeSet, error) {
	slog.Info("comparing commits", "from", fromHash, "to", toHash)

	fromCommit, err := r.repo.CommitObject(plumbing.NewHash(fromHash))
	if err != nil {
		return model.ChangeSet{}, indexer.NewDomainError(indexer.CodeCommitNotFound, fmt.Sprintf("from commit %s not found", fromHash), err)
	}

	toCommit, err := r.repo.CommitObject(plumbing.NewHash(toHash))
	if err != nil {
		return model.ChangeSet{}, indexer.NewDomainError(indexer.CodeCommitNotFound, fmt.Sprintf("to commit %s not found", toHash), err)
	}

	fromTree, err := fromCommit.Tree()
	if err != nil {
		return model.ChangeSet{}, indexer.NewDomainError(indexer.CodeGitOperationFailed, "failed to get from tree", err)
	}

	toTree, err := toCommit.Tree()
	if err != nil {
		return model.ChangeSet{}, indexer.NewDomainError(indexer.CodeGitOperationFailed, "failed to get to tree", err)
	}

	changes, err := fromTree.Diff(toTree)
	if err != nil {
		return model.ChangeSet{}, indexer.NewDomainError(indexer.CodeGitOperationFailed, "failed to diff trees", err)
	}

	cs := model.ChangeSet{
		CommitSHA: toHash,
	}

	for _, change := range changes {
		// Insert
		if change.From.Name == "" && change.To.Name != "" {
			cs.FilesAdded = append(cs.FilesAdded, change.To.Name)
		} else if change.From.Name != "" && change.To.Name == "" {
			// Delete
			cs.FilesDeleted = append(cs.FilesDeleted, change.From.Name)
		} else if change.From.Name != "" && change.To.Name != "" {
			// Modify or Rename
			if change.From.Name != change.To.Name {
				// Treat rename as delete and addition
				cs.FilesDeleted = append(cs.FilesDeleted, change.From.Name)
				cs.FilesAdded = append(cs.FilesAdded, change.To.Name)
			} else {
				cs.FilesModified = append(cs.FilesModified, change.To.Name)
			}
		}
	}

	return cs, nil
}

func (r *GoGitRepository) ReadFileAtCommit(ctx context.Context, commitHash, filePath string) ([]byte, error) {
	c, err := r.repo.CommitObject(plumbing.NewHash(commitHash))
	if err != nil {
		return nil, indexer.NewDomainError(indexer.CodeCommitNotFound, fmt.Sprintf("commit %s not found", commitHash), err)
	}

	tree, err := c.Tree()
	if err != nil {
		return nil, indexer.NewDomainError(indexer.CodeGitOperationFailed, "failed to get commit tree", err)
	}

	file, err := tree.File(filePath)
	if err != nil {
		return nil, indexer.NewDomainError(indexer.CodeGitOperationFailed, fmt.Sprintf("file %s not found in commit %s", filePath, commitHash), err)
	}

	reader, err := file.Reader()
	if err != nil {
		return nil, indexer.NewDomainError(indexer.CodeGitOperationFailed, "failed to open file reader", err)
	}
	defer reader.Close()

	content, err := io.ReadAll(reader)
	if err != nil {
		return nil, indexer.NewDomainError(indexer.CodeGitOperationFailed, "failed to read file content", err)
	}

	return content, nil
}
