package contracts

import (
	"context"

	"github.com/thinkbattleground/cce/shared/protocol/v1/plugin"
)

// LanguageParserClient contract defines client methods to interact with parser plugins.
type LanguageParserClient interface {
	GetMetadata(ctx context.Context) (*plugin.PluginMetadata, error)
	ParseFile(ctx context.Context, filePath string, content []byte) (*plugin.ParseResponse, error)
	Close() error
}
