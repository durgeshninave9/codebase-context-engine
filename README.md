# Codebase Context Engine (CCE) - MVP Reusable Core & CLI

Welcome to the **Codebase Context Engine (CCE)** repository. This branch has been structured specifically for the **MVP Release**, prioritizing rapid validation of the core ingestion and context tracing pipeline over distributed microservices.

Instead of distributed containers, CCE runs as a **single reusable core engine** called directly by a lightweight **CLI application** which writes to a local **SQLite** database.

---

## MVP Architecture Workflow

```
[Git Repo / Local Dir] 
       │ (Crawl / Walk files)
       ▼
  [core/indexer]
       │
       ▼
  [core/parser] ──(Orchestrates via registry)──► [plugins/go-parser]
       │                                              │ (AST extraction)
       ▼                                              ▼
  [core/graph] ◄────────────────────────────── [UCM Code Units]
       │ (Compile containment & caller edges)
       ▼
 [core/storage] ──(SQL Transaction)───────────► [Local SQLite (cce.db)]
       │
       ▼
 [services/cli] (cce search / callers / context)
```

---

## Directory Structure

```
cce-root/
├── api/                      # Protobuf specifications
│   └── v1/
│       ├── cce_plugin.proto  # gRPC plugin contract for parsers
│       └── ucm.proto         # Universal Code Model schemas
├── core/                     # Core Business Logic Engine (Reusable Go Module)
│   ├── model/                # Shared domain models (Repository, File, Symbol, Relationship, ChangeSet)
│   ├── indexer/              # Crawls local directories for target source files
│   ├── parser/               # Parser orchestration layer
│   │   ├── contracts/        # gRPC plugin client interfaces
│   │   ├── sdk/              # Conversion helpers mapping UCM Protobuf to domain model Symbols
│   │   ├── registry/         # Maps file extensions to active parser connections
│   │   ├── loader/           # Connects and registers parser clients
│   │   └── parser.go         # Core parser orchestrator
│   ├── graph/                # Code-graph compilation
│   │   ├── model/            # Node/Edge graph models
│   │   ├── builder/          # Links symbols into structural call edges
│   │   ├── resolver/         # Cross-reference namespace import resolver
│   │   └── algorithms/       # Path finding and cycle detection
│   ├── context/              # Context attention window compiler
│   │   ├── resolver/         # Adjacent graph nodes resolver
│   │   ├── assembler/        # Compiles contextual segments into the context window
│   │   ├── cache/            # Thread-safe context memory cache
│   │   └── context.go        # Context coordinator
│   ├── storage/              # Provider-agnostic Storage layer
│   │   ├── storage.go        # Storage interface definition
│   │   ├── repository/       # Repository high-level query helpers
│   │   ├── sqlite/           # SQLite driver (CGO-free glebarez/go-sqlite)
│   │   ├── postgres/         # PostgreSQL driver skeleton (jackc/pgx)
│   │   └── memory/           # InMemory driver (thread-safe sync.Map mock)
│   ├── engine.go             # High-level engine coordinator facade
│   └── go.mod
├── deployments/              # Infrastructure Configuration (Simplified)
│   ├── docker/               # Dockerfiles for CLI and Parser Plugin
│   │   ├── Dockerfile.cli
│   │   └── Dockerfile.go-parser
│   └── docker-compose.yml    # Development dependencies (Postgres & Jaeger only)
├── plugins/                  # AST Parser Plugins
│   └── go-parser/            # Go AST parser gRPC plugin (Go Module)
├── services/                 # Applications / Clients
│   └── cli/                  # Command Line Interface (Go Module)
│       ├── main.go           # CLI command handlers and entry point
│       └── go.mod
├── shared/                   # Common Libraries (Go Module)
│   ├── config/               # Configuration loader
│   ├── logger/               # slog structured logger
│   ├── tracer/               # OpenTelemetry tracer initializer
│   └── go.mod
├── Makefile                  # Task automation (build, test, format)
├── buf.yaml                  # Protobuf buf linter config
├── buf.gen.yaml              # Protobuf buf code generation config
└── go.work                   # Go Workspace definition
```

---

## Storage Layer Schema

For the MVP, we map all code units and graph dependencies onto two relational tables:

1. **`nodes` Table**:
   - `id` (TEXT PRIMARY KEY): Deterministic symbol hash.
   - `repo_id` (TEXT): Unique ID of the repository.
   - `file_path` (TEXT): Relative path to source file.
   - `name` (TEXT): Short symbol name.
   - `fully_qualified_name` (TEXT): Fully qualified symbol name.
   - `kind` (INTEGER): Symbol type enum (e.g. FUNCTION, STRUCT, INTERFACE).
   - `signature` (TEXT): Code signature.
   - `documentation` (TEXT): Extracted comments/docstring.

2. **`edges` Table**:
   - `from_id` (TEXT), `to_id` (TEXT): Identifiers referencing nodes.
   - `type` (INTEGER): Relationship type enum (e.g., `RelationTypeCalls`, `RelationTypeContains`).
   - `file_path` (TEXT), `start_line` (INTEGER), `start_column` (INTEGER): Precise location of edge reference.

---

## Build and Run

### 1. Compile Protobufs
```bash
# Generate UCM and Plugin structs to shared/protocol
make proto-gen
```

### 2. Tidy and Test
```bash
# Tidy all module dependencies in the workspace
make tidy

# Run all workspace tests (CGO-free, offline)
make test
```

### 3. Compile Binaries
```bash
# Compiles CLI 'cce' and plugin 'go-parser' to bin/
make build
```

---

## MVP Workflows

### Step 1: Index Repository
To walk, parse, and graph compile a target codebase:
```bash
# Runs synchronously and writes nodes & edges to a local cce.db file
./bin/cce index /path/to/target/repository
```

### Step 2: Query Context
Run queries against the generated database:
```bash
# Search for a symbol
./bin/cce search UserService

# Trace who calls a function
./bin/cce callers CreateInvoice

# Trace who is called by a function
./bin/cce callees CreateInvoice

# Retrieve target code snippet, docstring, callers, and callees (attention window)
./bin/cce context CreateInvoice
```
