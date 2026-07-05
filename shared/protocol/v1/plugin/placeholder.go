package plugin

import (
	"context"

	"github.com/thinkbattleground/cce/shared/protocol/v1/ucm"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/runtime/protoimpl"
)

type Empty struct {
	state         protoimpl.MessageState
	sizeCache     protoimpl.SizeCache
	unknownFields protoimpl.UnknownFields
}

func (*Empty) ProtoMessage() {}

type PluginMetadata struct {
	state         protoimpl.MessageState
	sizeCache     protoimpl.SizeCache
	unknownFields protoimpl.UnknownFields

	Name                string   `protobuf:"bytes,1,opt,name=name,proto3" json:"name,omitempty"`
	Version             string   `protobuf:"bytes,2,opt,name=version,proto3" json:"version,omitempty"`
	SupportedExtensions []string `protobuf:"bytes,3,rep,name=supported_extensions,json=supportedExtensions,proto3" json:"supported_extensions,omitempty"`
}

func (*PluginMetadata) ProtoMessage() {}

type ParseRequest struct {
	state         protoimpl.MessageState
	sizeCache     protoimpl.SizeCache
	unknownFields protoimpl.UnknownFields

	FilePath    string `protobuf:"bytes,1,opt,name=file_path,json=filePath,proto3" json:"file_path,omitempty"`
	FileContent []byte `protobuf:"bytes,2,opt,name=file_content,json=fileContent,proto3" json:"file_content,omitempty"`
}

func (*ParseRequest) ProtoMessage() {}

type ParseResponse struct {
	state         protoimpl.MessageState
	sizeCache     protoimpl.SizeCache
	unknownFields protoimpl.UnknownFields

	Payload       *ucm.UniversalCodePayload `protobuf:"bytes,1,opt,name=payload,proto3" json:"payload,omitempty"`
	ParsingErrors []string                  `protobuf:"bytes,2,rep,name=parsing_errors,json=parsingErrors,proto3" json:"parsing_errors,omitempty"`
}

func (*ParseResponse) ProtoMessage() {}

// LanguageParserPluginClient is the client API for LanguageParserPlugin service.
type LanguageParserPluginClient interface {
	GetMetadata(ctx context.Context, in *Empty, opts ...grpc.CallOption) (*PluginMetadata, error)
	ParseFile(ctx context.Context, in *ParseRequest, opts ...grpc.CallOption) (*ParseResponse, error)
}

type languageParserPluginClient struct {
	cc grpc.ClientConnInterface
}

func NewLanguageParserPluginClient(cc grpc.ClientConnInterface) LanguageParserPluginClient {
	return &languageParserPluginClient{cc}
}

func (c *languageParserPluginClient) GetMetadata(ctx context.Context, in *Empty, opts ...grpc.CallOption) (*PluginMetadata, error) {
	out := new(PluginMetadata)
	err := c.cc.Invoke(ctx, "/cce.plugin.v1.LanguageParserPlugin/GetMetadata", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *languageParserPluginClient) ParseFile(ctx context.Context, in *ParseRequest, opts ...grpc.CallOption) (*ParseResponse, error) {
	out := new(ParseResponse)
	err := c.cc.Invoke(ctx, "/cce.plugin.v1.LanguageParserPlugin/ParseFile", in, out, opts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

// LanguageParserPluginServer is the server API for LanguageParserPlugin service.
type LanguageParserPluginServer interface {
	GetMetadata(context.Context, *Empty) (*PluginMetadata, error)
	ParseFile(context.Context, *ParseRequest) (*ParseResponse, error)
	mustEmbedUnimplementedLanguageParserPluginServer()
}

type UnimplementedLanguageParserPluginServer struct{}

func (UnimplementedLanguageParserPluginServer) GetMetadata(context.Context, *Empty) (*PluginMetadata, error) {
	return nil, nil
}
func (UnimplementedLanguageParserPluginServer) ParseFile(context.Context, *ParseRequest) (*ParseResponse, error) {
	return nil, nil
}
func (UnimplementedLanguageParserPluginServer) mustEmbedUnimplementedLanguageParserPluginServer() {}

func RegisterLanguageParserPluginServer(s grpc.ServiceRegistrar, srv LanguageParserPluginServer) {
	s.RegisterService(&LanguageParserPlugin_ServiceDesc, srv)
}

var LanguageParserPlugin_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "cce.plugin.v1.LanguageParserPlugin",
	HandlerType: (*LanguageParserPluginServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "GetMetadata",
			Handler:    _LanguageParserPlugin_GetMetadata_Handler,
		},
		{
			MethodName: "ParseFile",
			Handler:    _LanguageParserPlugin_ParseFile_Handler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "v1/cce_plugin.proto",
}

func _LanguageParserPlugin_GetMetadata_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(Empty)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(LanguageParserPluginServer).GetMetadata(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/cce.plugin.v1.LanguageParserPlugin/GetMetadata",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(LanguageParserPluginServer).GetMetadata(ctx, req.(*Empty))
	}
	return interceptor(ctx, in, info, handler)
}

func _LanguageParserPlugin_ParseFile_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(ParseRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(LanguageParserPluginServer).ParseFile(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/cce.plugin.v1.LanguageParserPlugin/ParseFile",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(LanguageParserPluginServer).ParseFile(ctx, req.(*ParseRequest))
	}
	return interceptor(ctx, in, info, handler)
}
