# Engineering Knowledge Platform (EKP) - CCE Architecture Design Document

**Author:** Principal Architect & Staff Software Engineer  
**Date:** July 5, 2026  
**Status:** PROPOSED (Ready for Senior Engineering & Architecture Review)  

---

## 0. MVP Architecture Pivot (July 2026)

To accelerate initial product validation and reduce operational complexity, CCE has pivoted from a distributed microservice setup (API Gateway, Ingestor, Parser Worker, Analyzer) communicating via NATS JetStream, Neo4j, and OpenSearch to a **single reusable core engine** invoked directly by a lightweight **CLI application**.

### Key MVP Design Choices:
1. **Core Engine Focus**:
   Consolidates CCE repository walking, gRPC AST parsing plugin coordination, dependency graph edge calculation, and attention window compilation into a single `core/` package module. This core package can be reused by a CLI now, and REST APIs, MCP servers, or workers in the future.
2. **Relational Graph Storage**:
   Replaces Neo4j and OpenSearch with **SQLite or PostgreSQL** exclusively. Code nodes and call edges are mapped onto standard SQL tables (`nodes` and `edges`). Business logic accesses database resources via a clean, decoupled `Storage` interface in `core/storage` to ensure Neo4j and OpenSearch can be added later without refactoring.
3. **Synchronous Local Pipelines**:
   Postpones distributed event broker NATS and Kubernetes task queues. Files are walked, sent to the localhost gRPC Go AST parser plugin, parsed to UCM, linked into call hierarchies, and written to SQLite synchronously inside the CLI execution context.
4. **Postponed Features**:
   Multi-tenancy, vector database/RAG embeddings, live inotify watchers, authentication, authorization, external integrations (Slack, Jira, etc.), Helm charts, and microservice orchestration are postponed and will be reintroduced in Phase 2/3.

### New Module Organization:
- `core/`: Indexer, parser plugin client, UCM normalizer, relationship builder, context compiler, and SQL storage interface.
- `services/cli/`: Lightweight command-line interface (`cce index`, `cce search`, `cce callers`, `cce callees`, `cce context`).
- `plugins/go-parser/`: Decoupled localhost gRPC Go parser plugin.
- `shared/`: Config, logger, tracer common dependencies.

---

## 1. Product Vision

Large language models (LLMs) and agentic developer tools are fundamentally limited when dealing with enterprise-scale repositories. Existing solutions rely heavily on vector-only Retrieval-Augmented Generation (RAG). While vectors excel at semantic lookup, they fail at structural accuracy—they cannot trace a call stack, calculate impact analysis, identify database schema alterations, verify API route signatures, or understand code dependency networks.

The **Codebase Context Engine (CCE)** is designed to address this limitation by evolving from a passive source code indexer into a comprehensive **Engineering Knowledge Platform (EKP)**. CCE does not stop at code syntax; it links the static code configuration to runtime infrastructure, services, database tables, message queues, deployments, and organizational ownership structures.

```
+---------------------------------------------------------------------------------+
|                         Engineering Knowledge Platform (EKP)                    |
+---------------------------------------------------------------------------------+
|                                                                                 |
|  [Code Layer]          Go / Java / Python AST Symbols & Call Graphs             |
|       |                                                                         |
|       v IMPORTS / CALLS                                                         |
|  [Architecture Layer]  REST APIs / gRPC Services / Message Queues               |
|       |                                                                         |
|       v READS / WRITES / USES                                                   |
|  [Infra Layer]         Terraform / Kubernetes Pods / DB Schemas & Tables        |
|       |                                                                         |
|       v OWNS / DEPLOYS                                                          |
|  [Organizational]      Teams / Developers / Slack / PagerDuty / Docs            |
|                                                                                 |
+---------------------------------------------------------------------------------+
```

By combining **AST Parsing**, **Static Analysis**, **Universal Code Model (UCM)** normalization, **Graph Relationships**, and **Full-Text Indexing**, CCE serves as a high-performance repository indexer, dynamic call graph engine, API discovery pipeline, and semantic lookup engine. It builds a structured, high-fidelity knowledge graph of software codebases, providing deterministic queries and structured context packages for developer tools, IDEs, and AI coding agents.

---

## 2. User Personas

### Persona A: The AI Developer Agent (Machine-to-Machine)
* **Description:** Autonomous coding agents executing code modifications, refactorings, and migrations.
* **Core Pain Points:** High latency in fetching files, hallucination of API routes or method signatures, and lack of awareness of upstream/downstream changes caused by editing a class.
* **CCE Value:** Queries the unified **Context API** to fetch code snippets, method signatures, callers, database tables, and API routes in a single round-trip.

### Persona B: The Platform Engineer / Architect
* **Description:** Tech leads and systems architects overseeing service structures across dozens of repositories.
* **Core Pain Points:** Architectural drift, undocumented microservice dependencies, broken REST schemas, and tracking SQL query patterns across services.
* **CCE Value:** Runs static drift audits across the multi-repo Architecture Graph to detect when controllers bypass service layers or execute unauthorized database joins.

### Persona C: The Developer Experience (DevEx) Engineer
* **Description:** Engineers tasked with onboarding developers, maintaining documentation portals, and providing internal developer portals (IDPs).
* **Core Pain Points:** Outdated Javadoc/Godoc, manual service catalog updates, and difficulties tracing code ownership.
* **CCE Value:** Serves as a dynamic index for internal portals, mapping ownership networks (CODEOWNERS) and microservice topologies automatically.

---

## 3. Functional Requirements

### 3.1 Repository Ingestion
* **Git Ingestion:** Clone and fetch git repositories, tracking branches, tags, and commits.
* **Language Detection:** Automatically detect programming languages in the project.
* **Incremental Synchronization:** Monitor files via git commit diff analysis (webhooks) to only index modified or added files. (File watchers are postponed to V2).
* **Workspace Isolation:** Isolate indexed data across tenants and repositories.

### 3.2 Parser Engine
* **UCM Serialization:** Parse source code structures and normalize outputs into the language-agnostic **Universal Code Model (UCM)**.
* **Symbol Resolution:** Resolve cross-file references and imports within the same package or module.
* **Dependency & Call Graph Extraction:** Detect call expressions (`A()` calls `B()`) and compile static call graphs. Track dependency paths: `Repository -> Package -> Module -> File -> Function`.

### 3.3 Endpoint & Database Analysis
* **API Discovery:** Extract REST endpoints, GraphQL resolvers, gRPC service definitions, and WebSocket handlers. Identify endpoints, HTTP methods, middlewares, auth models, and schemas.
* **Database Mapping:** Extract raw SQL queries, identify tables, joins, and relationships in ORMs (Hibernate, Prisma, GORM, SQLAlchemy). Detect database migrations.

### 3.4 Context & Search APIs
* **Context API:** Provide an attention-window API returning full symbol details, dependencies, API bindings, database writes, and owner metadata in a single payload.
* **Multi-Dimensional Search:** Expose search APIs to scan symbols, trace caller/callee paths, find implementations, and query configs.
* **Impact Analysis:** Return a list of downstream files and functions affected if a given function or module is modified.

---

## 4. Non-Functional Requirements

* **Performance:** Symbol lookup must execute in $< 50\text{ ms}$; Context API lookups (including graph traversal) must execute in $< 200\text{ ms}$.
* **Scalability:** Horizontal scaling of parse workers. Ingestion workloads are distributed across queues; workers are autoscaled based on message backlogs.
* **Multi-Tenancy:** Hard partition of data between distinct tenants using logical tenant IDs in Postgres, Neo4j, and OpenSearch.
* **Plugin-Based Extensibility:** A decoupled gRPC plugin architecture allowing language parsers and custom analyzers to run as independent services.
* **Observability:** Distributed tracing with OpenTelemetry, standard metric exporting (Prometheus format), and structured logging (Zap/Slog).
* **High Availability:** Active-active Kubernetes cluster deployment with stateful storage clustering (Postgres HA, Neo4j Causal Clusters, OpenSearch clusters).

---

## 5. High-Level Architecture

The architecture of CCE follows an event-driven microservices pattern. Go services interact via a NATS JetStream message broker. Parser workers run as decoupled gRPC servers, returning normalized UCM structures back to the core analyzer.

```
                                  +-----------------------+
                                  |     Git Repository    |
                                  +-----------+-----------+
                                              |
                                              | Git Webhook / Poll
                                              v
+------------------+              +-----------------------+
|   Query API      | -----------> |   Ingestion Service   |
| (Context / Search|              |    (Repo Manager)     |
+------------------+              +-----------+-----------+
                                              |
                                              | Publish: cce.repo.clone
                                              v
                                  +-----------------------+
                                  |    NATS JetStream     |
                                  +-----+-----------+-----+
                                        |           ^
                   Listen: cce.repo.clone           | Publish: cce.file.parsed
                                        v           |
                                  +-----------------+-----+
                                  |    Parser Service     | ---[gRPC]---> [gRPC Plugins]
                                  |   (Tree-Sitter / Go)  | <------------ (Python/Go/TS)
                                  +-----+-----------------+
                                        |
                                        | Publish: cce.analysis.completed
                                        v
                                  +-----------------------+
                                  |    NATS JetStream     |
                                  +-----+-----------+-----+
                                        |           |
             Listen: cce.analysis.completed         | Listen: cce.analysis.completed
                                        v           v
                                  +-----+---+   +---+-----+
                                  |  Sync   |   |  Sync   |
                                  | Postgres|   |  Neo4j  |
                                  +-----+---+   +---+-----+
                                        |           |
                   Listen: cce.analysis.completed   |
                                        v           |
                                  +-----+---+       |
                                  |  Sync   |       |
                                  |OpenSrc  |       |
                                  +-----+---+       |
                                        |           |
                                        v           v
+-------------------+             +-----+-----------+-----+
|  Query Service    | ----------->|    Storage Layer      |
|  (REST/gRPC API)  |             | (Postgres/Neo4j/OpenS)|
+-------------------+             +-----------------------+
```

### Components
1. **Ingestion Service (Repo Manager):** Clones, pulls, and watches repositories. Publishes indexing jobs.
2. **Parser Service (Workers):** Pulls tasks, delegates code segments to gRPC language plugins, and receives UCM outputs.
3. **Graph Builder & Analyzer Service:** Subscribes to raw UCM, resolves imports, compiles dependency trees, calls/callees, and maps structural data to infrastructure configurations (Kubernetes, Terraform).
4. **Sync Services (Postgres, Neo4j, OpenSearch):** Ingests structured analysis data into the respective stores.
5. **Query Service:** Gateway offering Context and Search APIs for developer interfaces and AI tools.

---

## 6. Component Diagram

The internal service interaction diagram details the specific Go packages, external databases, and the decoupled gRPC plugins:

```mermaid
graph TD
    subgraph Client Gateways
        Gateway[CCE API Gateway]
    end

    subgraph Internal Core Services
        Ingestion[cce-ingestor]
        Parser[cce-parser-worker]
        Analyzer[cce-analyzer]
        Query[cce-query-engine]
    end

    subgraph gRPC Plugins
        GoPlugin[Go Parser Plugin]
        TSPlugin[TS Parser Plugin]
        PyPlugin[Python Parser Plugin]
    end

    subgraph Messaging & Caching
        NATS[(NATS JetStream)]
        Redis[(Redis Cache)]
    end

    subgraph Storage Engines
        Postgres[(PostgreSQL Relational)]
        Neo4j[(Neo4j Graph Database)]
        OpenSearch[(OpenSearch Index)]
    end

    %% Flow lines
    Gateway -->|Trigger Index| Ingestion
    Gateway -->|Context / Search| Query
    
    Ingestion -->|1. Publish Job| NATS
    NATS -->|2. Pull Task| Parser
    Parser -->|gRPC call| GoPlugin
    Parser -->|gRPC call| TSPlugin
    Parser -->|gRPC call| PyPlugin
    Parser -->|3. Publish UCM Symbols| NATS
    NATS -->|4. Pull Symbols| Analyzer
    
    Analyzer -->|5. Write Relational Metadata| Postgres
    Analyzer -->|6. Write Graph Relationships| Neo4j
    Analyzer -->|7. Write Source Code Index| OpenSearch
    
    Query -->|Read Symbols| Postgres
    Query -->|Traverse Graph| Neo4j
    Query -->|Keyword Search| OpenSearch
    Query -.->|Cache Results| Redis
```

---

## 7. Data Flow

This diagram traces a git commit event through the pipeline to query availability:

```mermaid
sequenceDiagram
    autonumber
    participant Git as Git Server (GitHub/Gitlab)
    participant Ingest as Ingestion Service
    participant NATS as NATS JetStream
    participant Worker as Parser Worker
    participant Plugin as gRPC Parser Plugin
    participant DB as Postgres / Neo4j / OpenSearch
    participant API as Query API

    Git->>Ingest: Webhook: push event (Commit `0xabc`)
    Ingest->>Ingest: Pull Git Diff (Files changed: A.go, B.go)
    Ingest->>NATS: Publish: `cce.repo.change` {RepoId: 1, Commit: '0xabc', Files: ['A.go', 'B.go']}
    NATS->>Worker: Consume changes
    Worker->>Plugin: gRPC ParseFile(A.go)
    Plugin-->>Worker: Return UCM Payload
    Worker->>NATS: Publish: `cce.symbols.extracted` {UCM Payload}
    NATS->>DB: Sync Services write database models
    DB-->>DB: Process Graph Edges (Neo4j) & Index Text (OpenSearch)
    API->>DB: Query for Context API or Search
    DB-->>API: Return enriched context
```

---

## 8. Database Schema (PostgreSQL)

We use PostgreSQL for transactional data, tenant settings, repository indexing jobs, and core file/symbol records.

```sql
-- PostgreSQL Core Schema

CREATE TABLE tenants (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL UNIQUE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE repositories (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id UUID REFERENCES tenants(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    clone_url VARCHAR(1024) NOT NULL,
    branch VARCHAR(255) DEFAULT 'main',
    auth_secret_arn VARCHAR(512), -- Pointer to secret manager
    current_head VARCHAR(40), -- Git commit SHA
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(tenant_id, clone_url)
);

CREATE TABLE index_jobs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    repository_id UUID REFERENCES repositories(id) ON DELETE CASCADE,
    commit_sha VARCHAR(40) NOT NULL,
    status VARCHAR(50) NOT NULL, -- PENDING, PROCESSING, COMPLETED, FAILED
    error_message TEXT,
    started_at TIMESTAMP WITH TIME ZONE,
    completed_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE files (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    repository_id UUID REFERENCES repositories(id) ON DELETE CASCADE,
    path VARCHAR(1024) NOT NULL,
    sha256 VARCHAR(64) NOT NULL, -- For incremental verification
    language VARCHAR(50) NOT NULL,
    line_count INTEGER NOT NULL,
    size_bytes INTEGER NOT NULL,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(repository_id, path)
);

CREATE TABLE symbols (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    file_id UUID REFERENCES files(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    kind VARCHAR(50) NOT NULL, -- CLASS, FUNCTION, METHOD, STRUCT, INTERFACE, CONSTANT, VARIABLE
    start_line INTEGER NOT NULL,
    start_column INTEGER NOT NULL,
    end_line INTEGER NOT NULL,
    end_column INTEGER NOT NULL,
    signature TEXT,
    documentation TEXT,
    embedding VECTOR(1536), -- Optional pgvector field for hybrid lookup
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_symbols_file_kind ON symbols(file_id, kind);
CREATE INDEX idx_symbols_name ON symbols(name);
```

---

## 9. Graph Schema (Neo4j)

The Engineering Knowledge Graph represents structural elements, code behaviors, deployments, infrastructure, and ownership models as a network of nodes and edges.

```mermaid
graph TD
    %% Entities
    Team[Node: Team]
    Dev[Node: Developer]
    Repo[Node: Repository]
    File[Node: File]
    Func[Node: Function]
    API[Node: API Endpoint]
    Service[Node: Microservice]
    K8s[Node: Kubernetes Resource]
    DBTable[Node: DatabaseTable]
    Queue[Node: Message Queue/Topic]

    %% Relationships
    Team -->|OWNS| Service
    Dev -->|MEMBER_OF| Team
    Dev -->|COMMITTED| Repo
    Repo -->|CONTAINS| File
    File -->|DEFINES| Func
    Func -->|IMPLEMENTS| API
    Service -->|EXPOSES| API
    Service -->|DEPLOYS_TO| K8s
    Func -->|READS_WRITES| DBTable
    Func -->|PUBLISHES_SUBSCRIBES| Queue
    Service -->|DEPENDS_ON| DBTable
```

### Graph Node Labels
* `Repository` (id, name, tenant_id)
* `Microservice` (id, name, runtime, framework)
* `File` (id, path, language)
* `Class` / `Interface` / `Struct` (id, name, signature)
* `Function` / `Method` (id, name, signature)
* `API` (id, path, method, route, auth, request_schema, response_schema)
* `DatabaseTable` (id, name, engine)
* `KubernetesResource` (id, name, namespace, kind, replicas)
* `MessageQueueTopic` (id, name, broker_type)
* `Developer` (id, name, email)
* `Team` (id, name, slack_channel)

### Graph Edge Types
* `CONTAINS`: Structural hierarchy (e.g., `Repository -> File -> Function`)
* `CALLS`: Direct code execution from one method to another (e.g., `Function A -> Function B`)
* `IMPLEMENTS`: Subtyping (e.g., `Class C -> Interface D`)
* `IMPORTS`: File dependency (e.g., `File A -> File B`)
* `OWNS`: Author or team ownership (`Developer -> File` or `Team -> Microservice`)
* `MEMBER_OF`: Organization structure (`Developer -> Team`)
* `READS_WRITES`: Database execution (`Function -> DatabaseTable`)
* `DEFINES` / `EXPOSES`: API registration (`Function -> API` or `Microservice -> API`)
* `DEPLOYS_TO`: Infrastructure mapping (`Microservice -> KubernetesResource`)
* `PUBLISHES_SUBSCRIBES`: Event stream mapping (`Function -> MessageQueueTopic`)

---

## 10. Layered Indexing Architecture

To maintain high throughput and allow flexible data retrieval, CCE coordinates data processing across six distinct layers:

```
+---------------------------------------------------------------------------------+
| 1. RAW SOURCE LAYER       | Git Repository commits, file additions & edits      |
+---------------------------+-----------------------------------------------------+
| 2. AST LAYER              | Tree-sitter Concrete Syntax Tree (CST) building    |
+---------------------------+-----------------------------------------------------+
| 3. SYMBOLS LAYER (UCM)    | Standardized Scope, Function, and Class extraction |
+---------------------------+-----------------------------------------------------+
| 4. GRAPH LAYER            | Neo4j relationship mapping (CALLS, IMPLEMENTS)      |
+---------------------------+-----------------------------------------------------+
| 5. SEMANTIC LAYER         | Text split chunks -> pgvector embeddings           |
+---------------------------+-----------------------------------------------------+
| 6. BUSINESS METADATA LAYER| Owner matching, Kubernetes pods, deployment tags    |
+---------------------------------------------------------------------------------+
```

### Ingestion Stages
1. **Raw Source Layer:** Monitors changes via git webhook push events. Pulls down source file bytes.
2. **AST Layer:** Translates raw code bytes into Concrete Syntax Trees using tree-sitter.
3. **Symbols Layer:** Maps language-specific AST structures into the language-agnostic **Universal Code Model (UCM)**.
4. **Graph Layer:** Updates Neo4j. Resolves local scope and import resolutions to map dependencies.
5. **Semantic Layer:** Runs async background workers generating vector embeddings on symbols and docstrings for semantic AI search.
6. **Business Metadata Layer:** Scans configuration files (`docker-compose`, `helm`, `CODEOWNERS`, `kubernetes.yaml`) to enrich the graph nodes with operational contexts.

---

## 11. Incremental Indexing Strategy

To index repositories with millions of lines of code efficiently, CCE employs a multi-tiered incremental indexing strategy:

### 11.1 File Hash Matching (Local & Cache Layer)
* For every file found during repository walking, the worker computes a SHA-256 hash.
* The hash is checked against the database record (`files.sha256`).
* If the hash matches, the parser bypasses AST parsing, import extraction, and dependency generation, reusing the existing entries.

### 11.2 Git Commit Diff Tracking
* When Git signals a push event, CCE identifies the changed files between the parent commit ($C_{n-1}$) and the target commit ($C_n$) using:
  ```bash
  git diff-tree -r --no-commit-id --name-status C_parent C_target
  ```
* Files are classified into three actions:
  * **Added (A) / Modified (M):** Routed to the gRPC plugins for AST-to-UCM parsing.
  * **Deleted (D):** Sent to the cleanup queue to purge PostgreSQL symbols and remove Neo4j nodes.
* **MVP Optimization:** Live file watching (`inotify`) is deferred to V2 to prevent socket exhaustion and sync conflicts on local environments. In the MVP, indexing is strictly triggered via Git webhooks or manual batch imports.

### 11.3 Graph Integrity & Garbage Collection (GC)
* If an AST symbol is deleted or renamed, its Neo4j node and relationships must be cleaned up.
* **Cascading Cleanup:** Deleted nodes trigger a database cleanup of relationship edges (e.g., `CALLS`, `DEPENDS_ON`).
* An asynchronous cleaner worker scans for disconnected or orphaned nodes lacking structural `CONTAINS` relationships back to a valid repository path and garbage collects them.

---

## 12. Parsing Architecture & Universal Code Model (UCM)

All language parsers output a standardized **Universal Code Model (UCM)** serialized format. This normalizes AST outputs and decouples downstream analysis from programming language specifics.

### UCM Protocol Buffer Schema

```protobuf
syntax = "proto3";
package cce.v1.ucm;

enum SymbolKind {
  SYMBOL_KIND_UNSPECIFIED = 0;
  SYMBOL_KIND_MODULE = 1;
  SYMBOL_KIND_PACKAGE = 2;
  SYMBOL_KIND_CLASS = 3;
  SYMBOL_KIND_STRUCT = 4;
  SYMBOL_KIND_INTERFACE = 5;
  SYMBOL_KIND_FUNCTION = 6;
  SYMBOL_KIND_METHOD = 7;
  SYMBOL_KIND_VARIABLE = 8;
  SYMBOL_KIND_ANNOTATION = 9;
}

enum RelationType {
  RELATION_TYPE_UNSPECIFIED = 0;
  RELATION_TYPE_CONTAINS = 1;     // e.g. Class contains Method
  RELATION_TYPE_CALLS = 2;        // e.g. Function A calls Function B
  RELATION_TYPE_IMPLEMENTS = 3;   // e.g. Class C implements Interface D
  RELATION_TYPE_REFERENCES = 4;   // e.g. Function reads Variable
  RELATION_TYPE_IMPORTS = 5;      // e.g. File A imports File B
}

message Location {
  string file_path = 1;
  int32 start_line = 2;
  int32 start_column = 3;
  int32 end_line = 4;
  int32 end_column = 5;
}

message CodeUnit {
  string id = 1;                      // Globally unique deterministic hash
  SymbolKind kind = 2;
  string name = 3;
  string fully_qualified_name = 4;
  Location location = 5;
  string signature = 6;
  string documentation = 7;
  map<string, string> properties = 8; // Extensible metadata (annotations, modifiers)
}

message Relationship {
  string from_id = 1;                 // CodeUnit ID
  string to_id = 2;                   // CodeUnit ID
  RelationType type = 3;
  Location location = 4;              // Precise code location of the relation
}

message UniversalCodePayload {
  string repository_id = 1;
  string commit_sha = 2;
  repeated CodeUnit units = 3;
  repeated Relationship relationships = 4;
}
```

---

## 13. Search & Context Architecture

CCE offers a hybrid system that coordinates structural, keyword, relational, and contextual queries.

```
                             +-----------------------+
                             |   Query Request API   |
                             +-----------+-----------+
                                         |
                       +-----------------+-----------------+
                       |       Query Router / Dispatcher   |
                       +---+-----------------+---------+---+
                           |                 |         |
     Context API Lookups   |   Graph Queries |         | Full-Text / Regex Match
                           v                 v         v
                     +-----+-----+     +-----+-----+ +-+---------+
                     | Postgres  |     |   Neo4j   | |OpenSearch |
                     +-----------+     +-----------+ +-----------+
```

1. **The Context API (Primary for AI/IDEs):** Generates dense, structured context payloads containing targeted symbol code blocks, call logs, api endpoints, schemas, database tables, and ownership groups in a single call.
2. **Relational Search (Postgres):** High-speed exact searches for symbols (`class UserAccount`) and directories.
3. **Structural Graph Search (Neo4j):** Resolves dependency paths, callers/callees, interface implementations, and architectural boundaries.
4. **Full-Text & Regex Search (OpenSearch):** Used to perform fuzzy code search, regex text scans, code content searches, and documentation indexing.

---

## 14. API Specifications

The REST gateway API for CCE runs on HTTP/JSON. (Equivalent gRPC definitions are compiled from Protobufs).

```yaml
openapi: 3.0.3
info:
  title: Codebase Context Engine (CCE) API
  version: 1.0.0
paths:
  /api/v1/repositories:
    post:
      summary: Register a new repository for indexing
      requestBody:
        required: true
        content:
          application/json:
            schema:
              type: object
              properties:
                name:
                  type: string
                clone_url:
                  type: string
                branch:
                  type: string
      responses:
        '202':
          description: Indexing job accepted
  /api/v1/search/symbols:
    get:
      summary: Find symbols in the indexed codebase
      parameters:
        - name: query
          in: query
          required: true
          schema:
            type: string
        - name: kind
          in: query
          schema:
            type: string
            enum: [CLASS, FUNCTION, STRUCT, INTERFACE]
      responses:
        '200':
          description: List of matched symbols
  /api/v1/context/symbol:
    post:
      summary: Retrieve a rich context payload optimized for AI Agents and IDEs
      requestBody:
        required: true
        content:
          application/json:
            schema:
              type: object
              required: [repository_id, symbol_name]
              properties:
                repository_id:
                  type: string
                commit_sha:
                  type: string
                symbol_name:
                  type: string
                depth_limits:
                  type: object
                  properties:
                    call_graph:
                      type: integer
                      default: 2
                include_infrastructure:
                  type: boolean
                  default: true
      responses:
        '200':
          description: Context block containing symbol code, dependency mappings, databases, and owners.
  /api/v1/graph/traverse:
    get:
      summary: Get relationships (e.g. Callers, Implementations)
      parameters:
        - name: symbol_id
          in: query
          required: true
          schema:
            type: string
        - name: direction
          in: query
          required: true
          schema:
            type: string
            enum: [UPSTREAM, DOWNSTREAM]
        - name: max_depth
          in: query
          schema:
            type: integer
            default: 3
      responses:
        '200':
          description: Returns nodes and edges array
  /api/v1/analysis/impact:
    get:
      summary: Identify downstream impacts of changing a symbol
      parameters:
        - name: symbol_id
          in: query
          required: true
          schema:
            type: string
      responses:
        '200':
          description: Return affected files, functions, and teams
```

---

## 15. Repository Structure

The physical directory hierarchy for the CCE codebase follows standard Go project layouts:

```
cce-root/
├── .github/                  # CI/CD Workflows
├── api/                      # OpenAPI specifications and protobuf definitions
│   ├── openapi.yaml
│   ├── v1/
│   │   ├── cce.proto
│   │   ├── ucm.proto         # Universal Code Model schema
│   │   └── cce_plugin.proto  # gRPC plugin contract
├── cmd/                      # Main entry points for CCE binaries
│   ├── cce-gateway/          # REST/gRPC API gateway
│   ├── cce-ingestor/         # Repository clone, watch and git controller
│   ├── cce-parser-worker/    # Core orchestrator parser microservice
│   └── cce-analyzer/         # AST analyzer, UCM normalizer and DB syncer
├── deployments/              # Kubernetes and Docker configs
│   ├── docker-compose.yml
│   └── k8s/
│       ├── deployments/
│       └── helm/
├── internal/                 # Private service code
│   ├── db/                   # Database drivers and ORM (Postgres, Neo4j, OpenSearch)
│   ├── events/               # Event subscriber and publisher abstractions
│   ├── parser/               # Core symbol resolution and AST mappings
│   └── tracer/               # OpenTelemetry tracing helpers
├── pkg/                      # Public libraries (usable by plugins)
│   └── protocol/             # Common schema definitions
├── plugins/                  # Decoupled plugin services directory
│   ├── ts-parser/            # TypeScript parser gRPC plugin (Node.js)
│   ├── go-parser/            # Go parser gRPC plugin (Go)
│   └── py-parser/            # Python parser gRPC plugin (Python)
├── go.mod
└── README.md
```

---

## 16. Go Package Organization

The `/internal` tree is divided into modules:

* `internal/db/postgres`: Implements database operations for saving file meta, raw symbols, indexing job states.
* `internal/db/neo4j`: Implements Cypher driver operations to commit graph components, trace path lines, and build calling hierarchies.
* `internal/db/opensearch`: Implements indexing tasks for raw source lines, comments, and READMEs.
* `internal/parser/plugin`: Implements client wrappers to coordinate calls out to external gRPC language parser plugins.
* `internal/events/nats`: Orchestrates NATS JetStream connectivity, topic creation, event delivery, and handling.

---

## 17. Event-Driven Architecture

CCE services coordinate via event streams on NATS JetStream.

### Event Subject Tree
* `cce.repo.registered`: Fired when a repository is added to the control plane.
* `cce.repo.clone`: Triggered when ingestion finishes cloning or pulling changes.
* `cce.file.changes`: Fired for every commit change, listing files added, modified, or deleted.
* `cce.file.parsed`: Emitted by parser workers after successfully building the Universal AST.
* `cce.analysis.completed`: Emitted after dependency, call graphs, API endpoints, and SQL queries are fully compiled.

---

## 18. Plugin System (Decoupled gRPC Architecture)

To support languages and analysis steps dynamically without recompiling CCE core services, CCE implements a Decoupled gRPC Plugin Architecture.

```
+---------------------+                      +------------------------+
|  CCE Core Worker    |   1. Register      |  Language Parser       |
|  (Orchestrator)     | <----------------- |  Plugin (gRPC Server)  |
|                     |                    |  (e.g., Python Service)|
|                     |   2. ParseFile     |                        |
|                     | -----------------> |  - Reads tree-sitter   |
|                     |  (path, bytes)     |  - Normalizes to UCM   |
|                     |                    |                        |
|                     |   3. UCM Protobuf  |                        |
|                     | <----------------- |                        |
+---------------------+                    +------------------------+
```

### The Plugin Service Contract (`cce_plugin.proto`)
```protobuf
syntax = "proto3";
package cce.plugin.v1;

import "ucm.proto";

service LanguageParserPlugin {
  rpc GetMetadata(Empty) returns (PluginMetadata);
  rpc ParseFile(ParseRequest) returns (ParseResponse);
}

message Empty {}

message PluginMetadata {
  string name = 1;
  string version = 2;
  repeated string supported_extensions = 3;
}

message ParseRequest {
  string file_path = 1;
  bytes file_content = 2;
}

message ParseResponse {
  cce.v1.ucm.UniversalCodePayload payload = 1;
  repeated string parsing_errors = 2;
}
```

* **Plugin Runtime:** Plugins run as external, independent gRPC servers (e.g. running TS parser in Node.js, Python parser in Python) registered with the orchestrator.
* **Benefits:** Isolation (plugin failures do not crash the core pipeline) and development flexibility (write parser plugins in their native runtime environments).

---

## 19. Security Considerations

### 19.1 Secret In-Flight Masking
* Codebases often contain accidental secrets (API keys, credentials, tokens).
* The **Parser Worker** runs a regex scanner during file parsing.
* Identified secrets are masked in the output UCM payload and replaced with `"[MASKED_SECRET]"` before saving to database engines.

### 19.2 Multi-Tenant Isolation
* **Storage Layer Isolation:** 
  * PostgreSQL tables require `tenant_id` filters on all queries, enforced via Row Level Security (RLS).
  * Neo4j uses tenant isolation keys as node properties, appending `WHERE n.tenant_id = $tenant_id` to all Cypher executions.
  * OpenSearch indices are partitioned per tenant: `idx-<tenant_id>-source-code`.

---

## 20. Deployment Architecture

CCE is containerized and deployable on Kubernetes. We use KEDA (Kubernetes Event-driven Autoscaling) to handle peak indexing workloads.

```
                                  Traffic In
                                      |
                                      v
                             +------------------+
                             |  Ingress/Router  |
                             +--------+---------+
                                      |
                   +------------------+------------------+
                   |                                     |
                   v                                     v
         +--------------------+                +--------------------+
         |    cce-gateway     |                |    cce-ingestor    |
         |  (Replicas: 3+)    |                |  (Replicas: 2+)    |
         +---------+----------+                +---------+----------+
                   |                                     |
                   +------------------+------------------+
                                      |
                                      v
                             +------------------+
                             |  NATS JetStream  |
                             +--------+---------+
                                      |
                   +------------------+------------------+
                   |                                     |
                   v (Scaled by KEDA)                    v (Scaled by KEDA)
         +--------------------+                +--------------------+
         | cce-parser-worker  |                |    cce-analyzer    |
         | (Orchestrates gRPC)|                |   (Builds Graph)   |
         +---------+----------+                +---------+----------+
                   |                                     |
                   v (Local/Service calls)               |
         +---------+----------+                          |
         |  gRPC Parser Pods  |                          |
         |   (Go / TS / Py)   |                          |
         +--------------------+                          |
                                                         v
                                               +---------+----------+
                                               |    Sync Services   |
                                               | (Write DB/Graph/OS)|
                                               +--------------------+
```

* **Autoscaling:** KEDA monitors NATS JetStream backlog depth (`cce.file.changes`). Workers scale out dynamically from $1$ to $N$ to process massive code bases and scale back to zero when idle.
* **Stateful Storage:** Postgres, Neo4j, and OpenSearch are deployed as clustered StatefulSets or external enterprise cloud resources.

---

## 21. Scaling Strategy

* **Worker Layer (Stateless):** Horizontally scale parser workers and gRPC plugins. Since AST extraction is CPU-bound, workers are scheduled on compute-optimized nodes.
* **Database (Postgres):** Vertically scaled for write-heavy workloads, using read-replicas for query traffic.
* **Graph Layer (Neo4j):** Causal Clustering with read-replicas handling traversed queries. Since codebase networks are highly dense, graphs are partitioned per tenant to prevent query latency growth.
* **Search Engine (OpenSearch):** Shared indices with data sharded by `tenant_id`. Document routing keys (`routing=tenant_id`) ensure search queries target specific shards.

---

## 22. Future Roadmap

### Phase 1: Core Code Graph (MVP - Months 1-3)
* **Goal:** A working structural code indexer.
* **Ingestion:** Git commit diff webhook ingester (no local file watcher).
* **Languages:** Go and TypeScript Tree-Sitter gRPC plugins.
* **Storage:** PostgreSQL (Symbols/Meta) + Neo4j (Call Graph).
* **API:** Basic symbol search and callers/callees traversal.

### Phase 2: Architectural Discovery (V2 - Months 4-6)
* **Goal:** Bridge code syntax and endpoints.
* **Languages:** Java and Python tree-sitter gRPC plugins.
* **Discovery:** API router mapping (REST paths, endpoints) and SQL/ORM query parsing.
* **API:** Context API (`/api/v1/context/symbol`) implementation.
* **Search:** OpenSearch integration for regex, code scans, and semantic vector indexing.

### Phase 3: Engineering Knowledge Platform (V3 - Months 7-9)
* **Goal:** Complete operational visibility.
* **Integrations:** Kubernetes configurations, Terraform maps, and CODEOWNERS parsing.
* **Tracing:** Mapping runtime metrics and OpenTelemetry trace spans directly back onto the static code graph.
* **Auditing:** Architecture drift checking and pull request blast-radius profiling.

---

## 23. Risks & Mitigations

### Risk 1: Memory Exhaustion on Large Graphs
* **Problem:** Loading a global multi-tenant codebase graph into memory for deep traversals could crash graph nodes.
* **Mitigation:** Impose execution depth limits (max 5 hops) on API graph calls. Use pagination on path expansions and partition graphs by tenant.

### Risk 2: Parsing Failures on Broken/Uncompilable Code
* **Problem:** Code loaded during active development might contain syntax errors and fail to compile.
* **Mitigation:** Tree-sitter handles uncompilable syntax gracefully by generating error nodes (`ERROR`) and recovering context immediately after the broken segment. CCE parses invalid files, skipping only the broken AST nodes.

### Risk 3: OpenSearch Storage Explosion
* **Problem:** Retaining multiple historic versions of raw code files results in rapid disk consumption.
* **Mitigation:** CCE only stores active branch configurations (e.g., `main`/`prod`) in the search index. Historical commit source code is left to the Git repository provider, storing only indexed metadata and commit hashes.

---

## 24. Technical Trade-offs

### Option A: Tree-Sitter vs. Language Server Protocol (LSP/LSIF)
* **LSP/LSIF:** Accurate semantic extraction, but requires running the compiler toolchain (e.g., resolving imports, installing `node_modules` or Go dependencies). High resource cost and fragile execution.
* **Tree-Sitter:** Quick, robust AST building. Does not require code compilation, resolving third-party module downloads, or setting up environments.
* **Decision:** **Tree-Sitter**. CCE acts as a repository indexer operating at high scale. Tree-Sitter guarantees parsing returns results, even on invalid syntax, with minimal CPU and memory footprints.

### Option B: Neo4j vs. Relational Graph Storage (PostgreSQL recursive CTEs)
* **Postgres CTEs:** Eliminates an extra infrastructure component (Neo4j). High-performing for simple 1-2 hop relationships.
* **Neo4j:** Native graph storage optimizing multi-hop lookups (e.g. "Find all paths between API route X and Table Y").
* **Decision:** **Neo4j** (alongside Postgres metadata). Tracing calls, interface implementations, and architectural boundaries requires deep, nested graph lookups. Doing this via Postgres joins is slow and complex to maintain.

### Option C: In-Process Runtimes (cgo/Wasm) vs. Decoupled gRPC Plugins
* **In-Process (cgo/Wasm):** Zero network latency, fast execution. However, cgo is hard to cross-compile, and compiling multiple languages inside Go requires complex setups. Wasm has strict sandbox boundaries and lacks mature tree-sitter libraries.
* **Decoupled gRPC:** Minor localhost network serialization latency ($<2\text{ms}$). However, it isolates worker threads from parser crashes and lets engineers write language parser plugins using native platforms (Node.js for TypeScript, Python for Python).
* **Decision:** **Decoupled gRPC**. The gain in plugin development independence and stability outweigh the minor localhost serialization cost.

---

## 25. Why CCE is Superior to Vector-Only RAG

A standard RAG implementation chunks files into text fragments (e.g. 500 characters), runs them through an embedding model, and saves them to a Vector DB. This model fails in programming environments:

| Feature / Scenario | Traditional Vector-Only RAG | Codebase Context Engine (CCE) |
| :--- | :--- | :--- |
| **Exact Call Tracing** | Fails. It cannot verify if `func A()` triggers `func B()`, relying on proximity search instead. | **Deterministic.** Traces calls via AST edges. |
| **Context Chunking** | Cuts code arbitrarily. Chunks may separate variable declarations from their usages. | **Structural.** AST scopes guarantee code sections stay structurally intact. |
| **Interface Implementations** | Fails to detect implementation relationships when file naming differs. | **Explicit.** Builds `IMPLEMENTS` edges between interfaces and classes. |
| **Impact Analysis** | Fails. Cannot identify which systems depend on a function. | **Deterministic.** Neo4j identifies dependent nodes across the entire workspace. |
| **API Boundary Verification** | Vulnerable to hallucinating API structures. | **Accurate.** Automatically extracts schema rules, methods, and routes from routing trees. |
| **Security Auditing** | Cannot reliably trace data flows from REST inputs to DB writes. | **Traceable.** Follows data flow edges (`API -> Controller -> Service -> Table`). |

By treating codebases as a structural relational system rather than flat text paragraphs, CCE provides the structural foundation required for developer tools and AI models.
