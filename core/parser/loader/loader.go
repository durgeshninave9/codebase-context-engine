package loader

import (
	"context"
	"fmt"

	"github.com/thinkbattleground/cce/core/parser/contracts"
	pb "github.com/thinkbattleground/cce/shared/protocol/v1/plugin"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type GrpcParserClient struct {
	conn   *grpc.ClientConn
	client pb.LanguageParserPluginClient
}

func NewGrpcParserClient(addr string) (*GrpcParserClient, error) {
	conn, err := grpc.Dial(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to parser plugin at %s: %w", addr, err)
	}

	return &GrpcParserClient{
		conn:   conn,
		client: pb.NewLanguageParserPluginClient(conn),
	}, nil
}

func (c *GrpcParserClient) GetMetadata(ctx context.Context) (*pb.PluginMetadata, error) {
	return c.client.GetMetadata(ctx, &pb.Empty{})
}

func (c *GrpcParserClient) ParseFile(ctx context.Context, filePath string, content []byte) (*pb.ParseResponse, error) {
	return c.client.ParseFile(ctx, &pb.ParseRequest{
		FilePath:    filePath,
		FileContent: content,
	})
}

func (c *GrpcParserClient) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}

// ConnectAndRegister dials the parser at address and registers it for the extensions.
func ConnectAndRegister(addr string, extensions []string, registry interface{ Register(ext string, client contracts.LanguageParserClient) }) error {
	client, err := NewGrpcParserClient(addr)
	if err != nil {
		return err
	}

	for _, ext := range extensions {
		registry.Register(ext, client)
	}
	return nil
}
