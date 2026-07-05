# CCE Architectural Review & Strategic Evolution Addendum
**From:** Principal Software Architect & Startup CTO  
**To:** Engineering Leadership Team  
**Date:** July 5, 2026  
**Status:** PROPOSED (To be reviewed alongside the CCE Architecture Design Document)

---

## Executive Summary

The initial Codebase Context Engine (CCE) design document outlines a robust foundation for standard source code AST indexing. However, to capture the startup market opportunity and build a sustainable long-term competitive moat, CCE must evolve from a passive **"Codebase Context Engine"** into an active **Engineering Knowledge Platform (EKP)**.

An EKP does not stop at code syntax. It links source code to runtime reality: microservices, database schemas, deployment pipelines, Kubernetes configurations, ownership structures, and developer workflows. By designing a language-agnostic **Universal Code Model (UCM)** and exposing a highly tailored **Context API** (instead of raw search), CCE can serve as the brain for AI agents, IDEs, and developer portals.

This document reviews the base architecture and introduces structural expansions, UCM schemas, plugin models, layered indexing stages, and a phased, low-risk roadmap to achieve this vision without over-engineering the MVP.

---

## 1. Evolution: Codebase Engine to Engineering Knowledge Platform (EKP)

### The Vision Shift
A code context engine is a retrieval pipeline for files and functions. An **Engineering Knowledge Platform** is the source of truth for the entire software engineering lifecycle. It provides structural visibility across the engineering stack, answering questions like: *"Which team owns the service that writes to this database column, and which Kubernetes namespace does it deploy to?"*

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

### Why This Shift Matters
* **For AI Agents:** AI agents cannot plan architectural changes if they only see code files. They need to understand API boundaries, infrastructure constraints, and service dependencies.
* **For Platform Engineers:** It bridges static code analysis with live infrastructure catalogs (e.g. Backstage), preventing documentation and architecture drift.
* **Trade-Offs:** Moving to an EKP increases metadata ingestion complexity and introduces third-party API dependencies (K8s APIs, Git providers). However, by keeping the MVP ingestion strictly static (parsing YAML/JSON configurations directly from the repository), we gain the benefits of EKP without requiring live cluster integrations in Phase 1.

---

## 2. The Universal Code Model (UCM)

To make CCE truly language-agnostic, parsers must not write language-specific AST structures directly to the database. Instead, every parser must emit a standardized **Universal Code Model (UCM)** format.

### UCM Protocol Buffer Schema (Proposed)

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

### Why the UCM is Essential
* **Language Agnosticism:** The core database syncer, query engines, and call-graph traversers only interact with UCM schemas. Adding a new language is simply a matter of writing a parser that outputs this protobuf format.
* **Trade-Offs:** Some language-specific syntax (such as C++ template specializations or TypeScript union types) may lose detail during normalization. We mitigate this by utilizing the `properties` map in the `CodeUnit` to preserve language-specific details for downstream queries.

---

## 3. Expanded Knowledge Graph Schema

We extend the graph database representation to include higher-level architectural, infrastructural, and organizational entities:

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

### New Node Entities
* **Microservice:** logical service boundary mapped to a repository or subdirectory (attributes: `name`, `runtime`, `framework`).
* **Kubernetes Resource:** deployment configurations extracted from yaml files (attributes: `namespace`, `kind`, `replicas`).
* **Message Queue / Topic:** messaging destinations extracted from configuration files (attributes: `name`, `broker_type` - e.g., Kafka, NATS).
* **Team:** organizational owner extracted from `CODEOWNERS` or identity provider synchronizations (attributes: `name`, `slack_channel`).

---

## 4. The Context API

Exposing standard symbol search forces AI agents to make multiple calls to compile context. We propose the **Context API**, which provides structured "attention windows" optimized for LLM contexts in a single round-trip.

### API Endpoint: `POST /api/v1/context/symbol`

#### Request Payload
```json
{
  "repository_id": "e4125dca-9759-450f-a9db-e78ff6c6a45d",
  "commit_sha": "a189f76a5bde8c2738fa0982d6199342551a82b1",
  "symbol_name": "src/services/UserService.ts:UserService.saveUser",
  "depth_limits": {
    "call_graph": 2,
    "dependencies": 1
  },
  "include_infrastructure": true,
  "include_ownership": true
}
```

#### Response Payload
```json
{
  "target_symbol": {
    "id": "usr_srv_save_user",
    "name": "saveUser",
    "signature": "async saveUser(user: User): Promise<User>",
    "code_snippet": "async saveUser(user: User): Promise<User> {\n  validateUser(user);\n  return this.db.insert(user);\n}",
    "documentation": "Saves a user record to the database after validating fields.",
    "file_path": "src/services/UserService.ts"
  },
  "context_relationships": {
    "dependencies": [
      { "symbol_id": "validate_user", "name": "validateUser", "relationship": "CALLS" }
    ],
    "callers": [
      { "symbol_id": "user_controller_create", "name": "createUserEndpoint", "relationship": "CALLED_BY" }
    ],
    "implementations": [],
    "infrastructure_bindings": {
      "apis": [
        { "route": "/api/v1/users", "method": "POST", "auth": "JWT" }
      ],
      "databases": [
        { "table_name": "users", "action": "INSERT" }
      ],
      "queues": [
        { "topic": "user.signup.events", "action": "PUBLISH" }
      ]
    },
    "metadata": {
      "owners": { "team": "Identity Team", "slack": "#team-identity" },
      "k8s_deployment": { "name": "user-service", "namespace": "prod-core" }
    }
  }
}
```

### Why the Context API Improves the Platform
* **Reduces Latency:** AI agents fetch a dense, self-contained context object in $1$ call rather than making $10$ sequential calls to fetch code, call graphs, database schemas, and owners.
* **Protects Context Windows:** By limiting graph traversals (via `depth_limits`), CCE filters out noise and fits the critical context exactly into the LLM's prompt window.

---

## 5. Decoupled gRPC Plugin Architecture

In the initial design, parser workers executed tree-sitter queries within the main Go process (via `cgo` or Wasm). To support third-party extensibility cleanly, we transition to a **Decoupled gRPC Plugin Architecture**.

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

### Why gRPC Plugins?
* **Write Parsers in Native Runtimes:** The TypeScript parser can be written in Node.js, and Python in Python, utilizing official language tooling instead of forcing all logic into Go or Wasm.
* **Isolation:** A crashed plugin process does not take down the main CCE worker queue.
* **Trade-Offs:** Introduces minor network overhead over IPC or localhost gRPC. However, this is negligible ($< 2\text{ms}$ per file) compared to the gains in system isolation and development ease.

---

## 6. Layered Indexing Architecture

To maintain high throughput and allow flexible data retrieval, CCE uses a **six-layer pipeline**:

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
1. **Raw Source Layer:** Monitors changes via git pull or local workspace watchers. Emits raw file bytes.
2. **AST Layer:** Fast syntax check. Translates source bytes to tree-sitter nodes.
3. **Symbols Layer:** Maps AST nodes to the Universal Code Model (UCM). Computes identifiers.
4. **Graph Layer:** Updates Neo4j. Performs local scope and import resolutions to map dependencies.
5. **Semantic Layer:** Runs async background workers to generate vector embeddings on symbols and docstrings for fuzzy AI search.
6. **Business Metadata Layer:** Scans YAML descriptors (`docker-compose`, `helm`, `CODEOWNERS`, `kubernetes.yaml`) to enrich the graph nodes with operational contexts.

---

## 7. Product Moats & Long-Term Competitive Advantages

To protect CCE from generic open-source tools and ensure long-term value, we build the following functional features into the architecture:

* **Static Architecture Drift Auditing:** Define architectural rules via Cypher queries (e.g. `MATCH (c:Controller)-[*]->(d:DBTable) WHERE NOT (c)-[:CALLS]->(:Service) RETURN c`). CCE alerts developers when code changes bypass structural layer guidelines.
* **Downstream Change Risk Profiler:** Provides a "Risk Index" for pull requests. By tracing call-graph depths and dependencies, CCE computes the blast radius of a code modification, suggesting targeted test suites and notifying downstream code owners automatically.
* **Dynamic-to-Static Mapping:** Integrate runtime traces (e.g. OpenTelemetry spans) back into the static graph. This displays the actual production traffic throughput alongside the static code layout, showing dead code blocks and path hotspots directly.

---

## 8. MVP Postponements (Reducing Scope Complexity)

To build a usable system within 3 months, we recommend deferring several complex features:

* **Postpone Local Real-time File Watching (`inotify`):** File system watchers scale poorly in containers and trigger write cascades on high-frequency branch switches. **MVP Alternative:** Rely strictly on Git webhook commit diff pushes and manual trigger pulls.
* **Postpone Dynamic Runtime Call Graphs:** Tracing live program executions requires runtime agents (like eBPF or AST instrumentations). **MVP Alternative:** Stick exclusively to static call graphs mapped from function calls and imports.
* **Postpone Multi-Repository Traversals:** Cross-repository imports require resolving external dependency lockfiles (e.g., `go.mod`, `package.json`). **MVP Alternative:** Build call graphs strictly scoped within individual repositories. Cross-service boundaries are resolved via static API route mapping.
* **Postpone Full WASM Sandboxing for Plugins:** WebAssembly ABI interfaces are complex to define and debug. **MVP Alternative:** Implement plugins as independent gRPC microservice processes running on localhost.

---

## 9. Phased Roadmap

Each phase is designed to be independently usable and deliver immediate engineering value.

```
       +-------------------------------------------------------+
       |   PHASE 1: Core Code Graph (MVP)                      |
       |   - Git commit diff ingester                          |
       |   - Go & TypeScript Tree-Sitter gRPC parsers          |
       |   - PostgreSQL (Symbols) + Neo4j (Call Graph)         |
       |   - basic Symbol and Caller search APIs               |
       +----------------------------+--------------------------+
                                    |
                                    v
       +-------------------------------------------------------+
       |   PHASE 2: Architectural Discovery (V2)               |
       |   - Python & Java parsers                             |
       |   - API & DB ORM extraction (REST, SQL query maps)    |
       |   - Context API implementation                        |
       |   - Opensearch full-text & semantic vector indexing   |
       +----------------------------+--------------------------+
                                    |
                                    v
       +-------------------------------------------------------+
       |   PHASE 3: Engineering Knowledge Platform (V3)        |
       |   - K8s, Terraform, and CODEOWNERS parsing            |
       |   - Dynamic OpenTelemetry span mapping                |
       |   - CI/CD integration & architectural drift checks    |
       +-------------------------------------------------------+
```

### Phase 1: Core Code Graph (MVP)
* **Goal:** A working structural code indexer.
* **Value:** Replaces grep. Developers can immediately search code symbols, trace method callers, and traverse file dependencies programmatically.

### Phase 2: Architectural Discovery (V2)
* **Goal:** Bridge the gap between code syntax and endpoints.
* **Value:** Provides AI agents and IDEs with the context API, letting them trace a Web REST request directly down to the database query it executes.

### Phase 3: Engineering Knowledge Platform (V3)
* **Goal:** Complete operational visibility.
* **Value:** Serves as the developer experience hub, tracing code ownership, deployment environments, active metrics, and guarding against architectural drift.
