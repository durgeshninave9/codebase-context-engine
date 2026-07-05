package indexer

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/thinkbattleground/cce/core/model"
)

// IndexLocalDir crawls the target directory and loads Go files (without Git history).
func (i *RepositoryIndexer) IndexLocalDir(ctx context.Context, dirPath string) ([]model.FileEntry, error) {
	slog.Info("indexing local directory (no git mode)", "path", dirPath)

	var entries []model.FileEntry
	err := filepath.Walk(dirPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			if info.Name() == ".git" || info.Name() == "vendor" || info.Name() == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}

		if !strings.HasSuffix(info.Name(), ".go") {
			return nil
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		file, err := os.Open(path)
		if err != nil {
			return fmt.Errorf("failed to open file %s: %w", path, err)
		}
		defer file.Close()

		content, err := io.ReadAll(file)
		if err != nil {
			return fmt.Errorf("failed to read file %s: %w", path, err)
		}

		relPath, err := filepath.Rel(dirPath, path)
		if err != nil {
			relPath = path
		}

		// Normalize slash characters to Unix forward slashes for portability
		relPath = filepath.ToSlash(relPath)

		entries = append(entries, model.FileEntry{
			FilePath:    relPath,
			Content:     content,
			ContentHash: i.CalculateHash(content),
		})

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to walk directory: %w", err)
	}

	slog.Info("local directory walk complete", "files_found", len(entries))
	return entries, nil
}
