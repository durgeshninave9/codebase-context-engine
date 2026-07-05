package model

// SymbolKind represents the type of a code unit symbol.
type SymbolKind int

const (
	SymbolKindUnspecified SymbolKind = iota
	SymbolKindModule
	SymbolKindPackage
	SymbolKindClass
	SymbolKindStruct
	SymbolKindInterface
	SymbolKindFunction
	SymbolKindMethod
	SymbolKindVariable
	SymbolKindAnnotation
	SymbolKindConstant
	SymbolKindComment
	SymbolKindImport
)

func (k SymbolKind) String() string {
	switch k {
	case SymbolKindModule:
		return "MODULE"
	case SymbolKindPackage:
		return "PACKAGE"
	case SymbolKindClass:
		return "CLASS"
	case SymbolKindStruct:
		return "STRUCT"
	case SymbolKindInterface:
		return "INTERFACE"
	case SymbolKindFunction:
		return "FUNCTION"
	case SymbolKindMethod:
		return "METHOD"
	case SymbolKindVariable:
		return "VARIABLE"
	case SymbolKindAnnotation:
		return "ANNOTATION"
	case SymbolKindConstant:
		return "CONSTANT"
	case SymbolKindComment:
		return "COMMENT"
	case SymbolKindImport:
		return "IMPORT"
	default:
		return "UNSPECIFIED"
	}
}

// RelationType represents the type of connection between symbols.
type RelationType int

const (
	RelationTypeUnspecified RelationType = iota
	RelationTypeContains
	RelationTypeCalls
	RelationTypeImplements
	RelationTypeReferences
	RelationTypeImports
)

func (t RelationType) String() string {
	switch t {
	case RelationTypeContains:
		return "CONTAINS"
	case RelationTypeCalls:
		return "CALLS"
	case RelationTypeImplements:
		return "IMPLEMENTS"
	case RelationTypeReferences:
		return "REFERENCES"
	case RelationTypeImports:
		return "IMPORTS"
	default:
		return "UNSPECIFIED"
	}
}

// Repository represents a git or local source code repository.
type Repository struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	CloneURL string `json:"clone_url"`
	Branch   string `json:"branch"`
}

// Location represents a precise position inside a source code file.
type Location struct {
	FilePath    string `json:"file_path"`
	StartLine   int    `json:"start_line"`
	StartColumn int    `json:"start_column"`
	EndLine     int    `json:"end_line"`
	EndColumn   int    `json:"end_column"`
}

// Symbol represents an extracted code element (class, function, variable, etc.).
type Symbol struct {
	ID                 string            `json:"id"`
	RepoID             string            `json:"repo_id"`
	Name               string            `json:"name"`
	FullyQualifiedName string            `json:"fully_qualified_name"`
	Kind               SymbolKind        `json:"kind"`
	Location           Location          `json:"location"`
	Signature          string            `json:"signature"`
	Documentation      string            `json:"documentation"`
	Properties         map[string]string `json:"properties"`
}

// Relationship represents a connection between two code symbols.
type Relationship struct {
	FromID   string       `json:"from_id"`
	ToID     string       `json:"to_id"`
	Type     RelationType `json:"type"`
	Location Location     `json:"location"`
}

// File represents a single source code file tracked by the engine.
type File struct {
	Path        string   `json:"path"`
	ContentHash string   `json:"content_hash"`
	SymbolIDs   []string `json:"symbol_ids"`
}

// ChangeSet represents a commit or local edit modification grouping.
type ChangeSet struct {
	CommitSHA     string   `json:"commit_sha"`
	FilesAdded    []string `json:"files_added"`
	FilesModified []string `json:"files_modified"`
	FilesDeleted  []string `json:"files_deleted"`
}

// Commit represents static commit metadata in a Git repository.
type Commit struct {
	Hash      string `json:"hash"`
	Author    string `json:"author"`
	Message   string `json:"message"`
	Timestamp int64  `json:"timestamp"`
}

// FileEntry represents a file path and its scanned contents (with checksum).
type FileEntry struct {
	FilePath    string `json:"file_path"`
	Content     []byte `json:"content"`
	ContentHash string `json:"content_hash"`
}
