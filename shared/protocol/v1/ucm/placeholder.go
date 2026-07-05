package ucm

import "google.golang.org/protobuf/runtime/protoimpl"

type SymbolKind int32

const (
	SymbolKind_SYMBOL_KIND_UNSPECIFIED SymbolKind = 0
	SymbolKind_SYMBOL_KIND_MODULE      SymbolKind = 1
	SymbolKind_SYMBOL_KIND_PACKAGE     SymbolKind = 2
	SymbolKind_SYMBOL_KIND_CLASS       SymbolKind = 3
	SymbolKind_SYMBOL_KIND_STRUCT      SymbolKind = 4
	SymbolKind_SYMBOL_KIND_INTERFACE   SymbolKind = 5
	SymbolKind_SYMBOL_KIND_FUNCTION    SymbolKind = 6
	SymbolKind_SYMBOL_KIND_METHOD      SymbolKind = 7
	SymbolKind_SYMBOL_KIND_VARIABLE    SymbolKind = 8
	SymbolKind_SYMBOL_KIND_ANNOTATION  SymbolKind = 9
)

type RelationType int32

const (
	RelationType_RELATION_TYPE_UNSPECIFIED RelationType = 0
	RelationType_RELATION_TYPE_CONTAINS    RelationType = 1
	RelationType_RELATION_TYPE_CALLS       RelationType = 2
	RelationType_RELATION_TYPE_IMPLEMENTS  RelationType = 3
	RelationType_RELATION_TYPE_REFERENCES  RelationType = 4
	RelationType_RELATION_TYPE_IMPORTS     RelationType = 5
)

type Location struct {
	state         protoimpl.MessageState
	sizeCache     protoimpl.SizeCache
	unknownFields protoimpl.UnknownFields

	FilePath    string `protobuf:"bytes,1,opt,name=file_path,json=filePath,proto3" json:"file_path,omitempty"`
	StartLine   int32  `protobuf:"varint,2,opt,name=start_line,json=startLine,proto3" json:"start_line,omitempty"`
	StartColumn int32  `protobuf:"varint,3,opt,name=start_column,json=startColumn,proto3" json:"start_column,omitempty"`
	EndLine     int32  `protobuf:"varint,4,opt,name=end_line,json=endLine,proto3" json:"end_line,omitempty"`
	EndColumn   int32  `protobuf:"varint,5,opt,name=end_column,json=endColumn,proto3" json:"end_column,omitempty"`
}

func (*Location) ProtoMessage() {}

type CodeUnit struct {
	state         protoimpl.MessageState
	sizeCache     protoimpl.SizeCache
	unknownFields protoimpl.UnknownFields

	Id                 string            `protobuf:"bytes,1,opt,name=id,proto3" json:"id,omitempty"`
	Kind               SymbolKind        `protobuf:"varint,2,opt,name=kind,proto3,enum=cce.v1.ucm.SymbolKind" json:"kind,omitempty"`
	Name               string            `protobuf:"bytes,3,opt,name=name,proto3" json:"name,omitempty"`
	FullyQualifiedName string            `protobuf:"bytes,4,opt,name=fully_qualified_name,json=fullyQualifiedName,proto3" json:"fully_qualified_name,omitempty"`
	Location           *Location         `protobuf:"bytes,5,opt,name=location,proto3" json:"location,omitempty"`
	Signature          string            `protobuf:"bytes,6,opt,name=signature,proto3" json:"signature,omitempty"`
	Documentation      string            `protobuf:"bytes,7,opt,name=documentation,proto3" json:"documentation,omitempty"`
	Properties         map[string]string `protobuf:"bytes,8,rep,name=properties,proto3" json:"properties,omitempty" protobuf_key:"bytes,1,opt,name=key,proto3" protobuf_val:"bytes,2,opt,name=value,proto3"`
}

func (*CodeUnit) ProtoMessage() {}

type Relationship struct {
	state         protoimpl.MessageState
	sizeCache     protoimpl.SizeCache
	unknownFields protoimpl.UnknownFields

	FromId   string       `protobuf:"bytes,1,opt,name=from_id,json=fromId,proto3" json:"from_id,omitempty"`
	ToId     string       `protobuf:"bytes,2,opt,name=to_id,json=toId,proto3" json:"to_id,omitempty"`
	Type     RelationType `protobuf:"varint,3,opt,name=type,proto3,enum=cce.v1.ucm.RelationType" json:"type,omitempty"`
	Location *Location    `protobuf:"bytes,4,opt,name=location,proto3" json:"location,omitempty"`
}

func (*Relationship) ProtoMessage() {}

type UniversalCodePayload struct {
	state         protoimpl.MessageState
	sizeCache     protoimpl.SizeCache
	unknownFields protoimpl.UnknownFields

	RepositoryId  string          `protobuf:"bytes,1,opt,name=repository_id,json=repositoryId,proto3" json:"repository_id,omitempty"`
	CommitSha     string          `protobuf:"bytes,2,opt,name=commit_sha,json=commitSha,proto3" json:"commit_sha,omitempty"`
	Units         []*CodeUnit     `protobuf:"bytes,3,rep,name=units,proto3" json:"units,omitempty"`
	Relationships []*Relationship `protobuf:"bytes,4,rep,name=relationships,proto3" json:"relationships,omitempty"`
}

func (*UniversalCodePayload) ProtoMessage() {}
func (m *UniversalCodePayload) Reset() { *m = UniversalCodePayload{} }
func (m *UniversalCodePayload) String() string { return m.RepositoryId }
