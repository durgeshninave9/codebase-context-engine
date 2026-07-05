package main

import (
	"context"
	"log"
	"net"

	pb "github.com/thinkbattleground/cce/shared/protocol/v1/plugin"
	ucmpb "github.com/thinkbattleground/cce/shared/protocol/v1/ucm"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

type GoParserServer struct {
	pb.UnimplementedLanguageParserPluginServer
}

func (s *GoParserServer) GetMetadata(ctx context.Context, req *pb.Empty) (*pb.PluginMetadata, error) {
	return &pb.PluginMetadata{
		Name:                "Go AST Parser",
		Version:             "1.0.0",
		SupportedExtensions: []string{".go"},
	}, nil
}

func (s *GoParserServer) ParseFile(ctx context.Context, req *pb.ParseRequest) (*pb.ParseResponse, error) {
	// A skeleton implementation returning a dummy UCM payload.
	// Production logic will use go/ast or tree-sitter.
	log.Printf("Parsing file: %s", req.FilePath)

	return &pb.ParseResponse{
		Payload: &ucmpb.UniversalCodePayload{
			RepositoryId: "dummy-repo-id",
			CommitSha:    "dummy-commit-sha",
			Units: []*ucmpb.CodeUnit{
				{
					Id:                 "dummy-unit-id-1",
					Kind:               ucmpb.SymbolKind_SYMBOL_KIND_FUNCTION,
					Name:               "main",
					FullyQualifiedName: "main.main",
					Location: &ucmpb.Location{
						FilePath:    req.FilePath,
						StartLine:   10,
						StartColumn: 1,
						EndLine:     15,
						EndColumn:   2,
					},
					Signature:     "func main()",
					Documentation: "Entry point function",
				},
			},
			Relationships: []*ucmpb.Relationship{},
		},
	}, nil
}

func main() {
	lis, err := net.Listen("tcp", ":50052")
	if err != nil {
		log.Fatalf("failed to listen on port 50052: %v", err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterLanguageParserPluginServer(grpcServer, &GoParserServer{})
	reflection.Register(grpcServer)

	log.Printf("Go Parser Plugin gRPC server listening on %s", lis.Addr().String())
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve gRPC: %v", err)
	}
}
