package parser

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/thinkbattleground/cce/core/parser/registry"
	pb "github.com/thinkbattleground/cce/shared/protocol/v1/plugin"
)

type ParserOrchestrator struct {
	Registry *registry.ParserRegistry
}

func NewParserOrchestrator(reg *registry.ParserRegistry) *ParserOrchestrator {
	return &ParserOrchestrator{Registry: reg}
}

// ParseSourceFile routes the file content to the appropriate registered language parser.
func (p *ParserOrchestrator) ParseSourceFile(ctx context.Context, filePath string, content []byte) (*pb.ParseResponse, error) {
	ext := filepath.Ext(filePath)
	if ext == "" {
		return nil, fmt.Errorf("file %s has no extension", filePath)
	}

	client, ok := p.Registry.Get(ext)
	if !ok {
		return nil, fmt.Errorf("no language parser registered for extension %s", ext)
	}

	return client.ParseFile(ctx, filePath, content)
}
