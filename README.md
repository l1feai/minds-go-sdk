# Minds Go SDK

The official Go client for **Akasha** -- the world's first cognitive database engine. Akasha unifies key-value storage, bi-temporal graph, vector search, SQL analytics, multi-layered memory, machine learning inference, neurosymbolic reasoning, spiking neural networks, Modern Hopfield Networks, and continual learning into a single, coherent substrate purpose-built for AI-native applications and autonomous systems.

This SDK provides idiomatic Go access to every Akasha capability across two distinct API surfaces: the **Control Plane** for tenant lifecycle and infrastructure management, and the **Runtime** for all database, cognitive, and ML operations against a live instance.

## Table of Contents

- [Installation](#installation)
- [Quick Start](#quick-start)
- [Architecture](#architecture)
- [Configuration](#configuration)
- [Control Plane API](#control-plane-api)
  - [Tenants](#tenants)
  - [Backups](#backups)
  - [Monitoring](#monitoring)
- [Runtime API](#runtime-api)
  - [Core Storage](#core-storage)
  - [Key-Value Store](#key-value-store)
  - [Graph Database](#graph-database)
  - [Vector Search](#vector-search)
  - [SQL Analytics](#sql-analytics)
  - [Memory System](#memory-system)
  - [Machine Learning](#machine-learning)
  - [Neurosymbolic Reasoning](#neurosymbolic-reasoning)
  - [Spiking Neural Networks](#spiking-neural-networks)
  - [Modern Hopfield Networks](#modern-hopfield-networks)
  - [Continual Learning](#continual-learning)
- [Error Handling](#error-handling)
- [Authentication](#authentication)
- [Batch Operations](#batch-operations)
- [Advanced Usage](#advanced-usage)
- [Dependencies](#dependencies)
- [Related Tools](#related-tools)
- [License](#license)

## Installation

```bash
go get github.com/l1feai/minds-go-sdk
```

Requires **Go 1.21** or later.

## Quick Start

```go
package main

import (
    "context"
    "fmt"
    "log"

    "github.com/l1feai/minds-go-sdk/akasha"
)

func main() {
    // Create a client pointing at your Akasha Control Plane
    client := akasha.NewClient("https://api.akasha.ai", "your-api-key")

    ctx := context.Background()

    // --- Control Plane: list tenants ---
    tenantsResp, err := client.ControlPlane().Tenants().List(ctx, nil)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Found %d tenants\n", tenantsResp.Total)

    // --- Runtime: connect to a live instance ---
    runtime := client.Runtime("https://my-instance.akasha.ai")

    // Store a key-value pair
    version, err := runtime.KV().Set(ctx, "user:1001", map[string]any{
        "name":  "Ada Lovelace",
        "email": "ada@example.com",
        "role":  "engineer",
    }, nil)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Stored at version %d\n", version)

    // Retrieve it
    item, err := runtime.KV().Get(ctx, "user:1001")
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Got: %v\n", item.Value)

    // Run a Cypher graph query
    rows, err := runtime.Graph().Cypher(ctx,
        "MATCH (u:User)-[:KNOWS]->(f:User) WHERE u.name = 'Ada' RETURN f.name")
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Friends: %v\n", rows)

    // Perform vector similarity search
    results, err := runtime.Vector().Search(ctx, "embeddings", []float32{0.1, 0.2, 0.3}, 5, nil)
    if err != nil {
        log.Fatal(err)
    }
    for _, r := range results {
        fmt.Printf("  %s (score: %.4f)\n", r.ID, r.Score)
    }

    // Run a SQL analytics query
    sqlRows, err := runtime.Analytics().SQL(ctx,
        "SELECT category, COUNT(*) as cnt FROM events GROUP BY category ORDER BY cnt DESC LIMIT 10")
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Analytics: %v\n", sqlRows)

    // Record an episodic memory
    episodeID, err := runtime.Memory().Episodic().Insert(ctx,
        "User completed onboarding flow successfully",
        "2026-02-17T10:30:00Z",
        map[string]any{"user_id": "1001", "source": "app"},
    )
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Recorded episode: %s\n", episodeID)
}
```

## Architecture

The SDK is organized around two distinct API surfaces that mirror Akasha's deployment model.

```
Client
  |
  +-- ControlPlane() --> ControlPlaneClient
  |     +-- Tenants()    --> TenantClient
  |     +-- Backups()    --> BackupClient
  |     +-- Monitoring() --> MonitoringClient
  |
  +-- Runtime(instanceURL) --> RuntimeClient
        +-- Core()           --> CoreRuntimeClient
        +-- KV()             --> KVClient
        +-- Graph()          --> GraphRuntimeClient
        +-- Vector()         --> VectorRuntimeClient
        +-- Analytics()      --> AnalyticsRuntimeClient
        +-- Memory()         --> MemoryRuntimeClient
        |     +-- Episodic()   --> EpisodicMemoryClient
        |     +-- Procedural() --> ProceduralMemoryClient
        |     +-- Resource()   --> ResourceMemoryClient
        |     +-- Vault()      --> VaultMemoryClient
        |     +-- Cognitive()  --> CognitiveMemoryClient
        +-- ML()             --> MLRuntimeClient
        +-- Neurosymbolic()  --> NeurosymbolicRuntimeClient
        +-- SNN()            --> SNNRuntimeClient
        +-- MHN()            --> MHNRuntimeClient
        +-- Continual()      --> ContinualRuntimeClient
```

**Control Plane** operations (tenant provisioning, backups, health checks) target the central management API. **Runtime** operations target a specific Akasha instance and cover all database, cognitive, and ML capabilities.

## Configuration

### Simple Client

For most use cases, create a client with a base URL and API key:

```go
client := akasha.NewClient("https://api.akasha.ai", "your-api-key")
```

### Advanced Configuration

For multi-tenant, agent-scoped, or custom-timeout scenarios, use `NewClientWithConfig`:

```go
client := akasha.NewClientWithConfig(akasha.Config{
    BaseURL:     "https://api.akasha.ai",
    APIKey:      "your-api-key",
    Timeout:     60 * time.Second,
    TenantID:    "tenant-abc-123",
    ReservoirID: "reservoir-main",
    AgentID:     "agent-planner-01",
    DataspaceID: "dataspace-prod",
})
```

### Config Fields

| Field | Type | Default | Description |
|-------|------|---------|-------------|
| `BaseURL` | `string` | -- | Control Plane API endpoint |
| `APIKey` | `string` | -- | Bearer token for authentication |
| `Timeout` | `time.Duration` | `30s` | HTTP request timeout |
| `TenantID` | `string` | `""` | Sent as `X-Akasha-Tenant` header |
| `ReservoirID` | `string` | `""` | Sent as `X-Akasha-Reservoir` header |
| `AgentID` | `string` | `""` | Sent as `X-Akasha-Agent` header |
| `DataspaceID` | `string` | `""` | Sent as `X-Akasha-Dataspace` header |

The namespace headers (`TenantID`, `ReservoirID`, `AgentID`, `DataspaceID`) are propagated on every request, enabling fine-grained isolation in multi-agent deployments.

---

## Control Plane API

### Tenants

Manage the lifecycle of Akasha tenants -- isolated database instances with their own storage, compute, and network endpoints.

**Types:**

- `Tenant` -- Full tenant record with `ID`, `OrgID`, `Name`, `Plan`, `Status`, `Endpoint`, `Region`, `CreatedAt`, `UpdatedAt`
- `TenantPlan` -- One of `TenantPlanFree`, `TenantPlanPro`, `TenantPlanEnterprise`
- `TenantStatus` -- One of `TenantStatusProvisioning`, `TenantStatusActive`, `TenantStatusSuspended`, `TenantStatusDeleting`
- `CreateTenantRequest` -- Fields: `OrgID`, `Name`, `Plan`, `Region`
- `UpdateTenantRequest` -- Optional fields: `Name`, `Plan`
- `ListTenantsQuery` -- Filter by `OrgID`, `Status`, `Limit`, `Offset`
- `ListTenantsResponse` -- Contains `Tenants []Tenant` and `Total int`

**Methods on `TenantClient`:**

```go
tenants := client.ControlPlane().Tenants()

// List tenants with optional filtering
resp, err := tenants.List(ctx, &akasha.ListTenantsQuery{OrgID: "org-42", Limit: 50})

// Get a single tenant
t, err := tenants.Get(ctx, "tenant-id")

// Create a new tenant
t, err := tenants.Create(ctx, &akasha.CreateTenantRequest{
    OrgID:  "org-42",
    Name:   "production-db",
    Plan:   akasha.TenantPlanPro,
    Region: "us-east-1",
})

// Update tenant settings
newName := "production-db-v2"
t, err := tenants.Update(ctx, "tenant-id", &akasha.UpdateTenantRequest{Name: &newName})

// Lifecycle management
t, err := tenants.Start(ctx, "tenant-id")   // resume a suspended tenant
t, err := tenants.Stop(ctx, "tenant-id")    // suspend an active tenant
err := tenants.Delete(ctx, "tenant-id")      // permanently delete
```

### Backups

Point-in-time backup and restore for any tenant.

**Types:**

- `Backup` -- Record with `BackupID`, `TenantID`, `Name`, `Description`, `SizeBytes`, `Status`, `CreatedAt`
- `CreateBackupRequest` -- Optional `Name` and `Description`

**Methods on `BackupClient`:**

```go
backups := client.ControlPlane().Backups()

// List all backups for a tenant
list, err := backups.List(ctx, "tenant-id")

// Create a backup
b, err := backups.Create(ctx, "tenant-id", &akasha.CreateBackupRequest{
    Name:        "pre-migration",
    Description: "Snapshot before schema migration",
})

// Get backup details
b, err := backups.Get(ctx, "tenant-id", "backup-id")

// Restore from backup
err := backups.Restore(ctx, "tenant-id", "backup-id")

// Delete a backup
err := backups.Delete(ctx, "tenant-id", "backup-id")
```

### Monitoring

Real-time health, usage metrics, and performance telemetry.

**Types:**

- `HealthStatus` -- Contains `Status`, `Timestamp`, and `Services` map
- `UsageMetrics` -- Nested `StorageGB`, `RequestsCount`, `BandwidthGB` with current/limit pairs
- `MetricsSnapshot` -- Timestamped metrics map

**Methods on `MonitoringClient`:**

```go
mon := client.ControlPlane().Monitoring()

health, err := mon.Health(ctx, "tenant-id")     // service health check
usage, err := mon.Usage(ctx, "tenant-id")        // storage, requests, bandwidth
metrics, err := mon.Metrics(ctx, "tenant-id")    // performance snapshot
```

---

## Runtime API

All runtime operations require connecting to a specific Akasha instance:

```go
runtime := client.Runtime("https://my-instance.akasha.ai")
```

### Core Storage

Low-level keyspace management, ACID transactions, full-text search, and maintenance operations.

**Types:**

- `KeyspaceInfo` -- `Name`, `Model`, `Config`, `CreatedAt`, `ItemCount`
- `TransactionInfo` -- `TxID`, `Status`, `StartedAt`

**Methods on `CoreRuntimeClient`:**

```go
core := runtime.Core()

// Engine statistics
stats, err := core.Stats(ctx)

// Keyspace CRUD
spaces, err := core.ListKeyspaces(ctx)
ks, err := core.CreateKeyspace(ctx, "users", "document", map[string]any{
    "replication_factor": 3,
})
ks, err := core.GetKeyspace(ctx, "users")
err := core.DeleteKeyspace(ctx, "users")

// Item CRUD within a keyspace
id, err := core.Store(ctx, "users", map[string]any{"name": "Alice", "age": 30})
item, err := core.Get(ctx, "users", id)
err := core.Delete(ctx, "users", id)

// Query with filter
items, err := core.Query(ctx, "users", map[string]any{"age": map[string]any{"$gt": 25}}, 100, 0)

// Full-text search across keyspaces
results, err := core.TextSearch(ctx, "machine learning", []string{"articles", "notes"}, 20)

// ACID transactions
tx, err := core.BeginTransaction(ctx)
// ... perform operations ...
err := core.CommitTransaction(ctx, tx.TxID)
// or: err := core.AbortTransaction(ctx, tx.TxID)

// Maintenance
analysis, err := core.Analyze(ctx, "users")
result, err := core.Compact(ctx, "users")
result, err := core.Reindex(ctx, "users")
err := core.ClearCache(ctx)
```

### Key-Value Store

High-performance key-value operations backed by an LSM-tree engine with MVCC versioning, TTL support, and atomic batch writes.

**Types:**

- `KVItem` -- `Key`, `Value` (any), `Version` (int64), `Metadata` (map)
- `KVScanResult` -- `Items`, `Cursor`, `HasMore`

**Methods on `KVClient`:**

```go
kv := runtime.KV()

// Basic CRUD
version, err := kv.Set(ctx, "session:abc", map[string]any{"user": "alice"}, nil)
item, err := kv.Get(ctx, "session:abc")
exists, err := kv.Exists(ctx, "session:abc")
err := kv.Delete(ctx, "session:abc")

// Set with TTL (seconds)
err := kv.SetEx(ctx, "otp:alice", "738291", 300)

// Atomic increment
newVal, err := kv.Incr(ctx, "counter:page-views", 1)

// Batch operations
items, err := kv.MGet(ctx, []string{"user:1", "user:2", "user:3"})
err := kv.MSet(ctx, []akasha.KVItem{
    {Key: "user:1", Value: map[string]any{"name": "Alice"}},
    {Key: "user:2", Value: map[string]any{"name": "Bob"}},
})

// Cursor-based scanning
result, err := kv.Scan(ctx, "user:", "", 100)
for result.HasMore {
    result, err = kv.Scan(ctx, "user:", result.Cursor, 100)
    // process result.Items
}
```

### Graph Database

Bi-temporal property graph with Cypher queries, full-text search, graph algorithms, microtheory namespaces, and schema introspection.

**Types:**

- `CypherResult` -- `Rows []map[string]any`
- `SearchResult` -- `EntityID`, `Score`

**Methods on `GraphRuntimeClient`:**

```go
graph := runtime.Graph()

// Cypher query
rows, err := graph.Cypher(ctx,
    "CREATE (a:Person {name: 'Alice'})-[:WORKS_AT]->(c:Company {name: 'Acme'}) RETURN a, c")

// Full-text search over graph entities
results, err := graph.TextSearch(ctx, "machine learning engineer", 10)

// Indexing
err := graph.EnsurePropertyIndex(ctx, "name")
stats, err := graph.IndexStats(ctx)

// Graph algorithms
scores, err := graph.PageRank(ctx, 0.85)
path, err := graph.ShortestPath(ctx, "node-a-id", "node-b-id")
components, err := graph.ConnectedComponents(ctx, true)  // true = strongly connected

// Microtheory namespacing (isolated graph partitions)
err := graph.MicrotheorySwitch(ctx, "physics-domain")
keyspace, err := graph.MicrotheoryKeyspace(ctx, "physics-domain")

// Schema introspection
schema, err := graph.SchemaMetadata(ctx)
```

### Vector Search

HNSW-indexed vector similarity search supporting cosine, Euclidean, and dot product distance metrics. Designed for embedding storage and retrieval at sub-millisecond latency.

**Types:**

- `VectorIndexInfo` -- `Name`, `Dimension`, `Metric` (cosine/euclidean/dot), `Count`, `Config`
- `VectorSearchResult` -- `ID`, `Score`, `Metadata`, `Vector`

**Methods on `VectorRuntimeClient`:**

```go
vec := runtime.Vector()

// Create an index
idx, err := vec.CreateIndex(ctx, "embeddings", 768, "cosine", map[string]any{
    "ef_construction": 200,
    "m":               16,
})

// List all indices
indices, err := vec.ListIndices(ctx)

// Add vectors with metadata
added, err := vec.Add(ctx, "embeddings",
    [][]float32{{0.1, 0.2, 0.3}, {0.4, 0.5, 0.6}},
    []string{"doc-1", "doc-2"},
    []map[string]any{{"title": "First"}, {"title": "Second"}},
)

// Similarity search with optional metadata filter
results, err := vec.Search(ctx, "embeddings", queryVector, 10, map[string]any{
    "category": "science",
})

// Delete vectors by ID
deleted, err := vec.DeleteVectors(ctx, "embeddings", []string{"doc-1"})

// Index statistics
stats, err := vec.GetStats(ctx, "embeddings")

// Persistence
err := vec.Save(ctx, "embeddings", "/backups/embeddings.idx")
err := vec.Load(ctx, "embeddings", "/backups/embeddings.idx")

// Delete an index
err := vec.DeleteIndex(ctx, "embeddings")
```

### SQL Analytics

Full SQL query engine with support for CSV, Parquet, and core keyspace data sources. Includes cost-based optimization, parallel execution, and query caching.

**Methods on `AnalyticsRuntimeClient`:**

```go
analytics := runtime.Analytics()

// Run SQL queries
rows, err := analytics.SQL(ctx,
    "SELECT region, SUM(revenue) as total FROM sales GROUP BY region HAVING total > 1000000")

// Register external data sources
err := analytics.RegisterCSV(ctx, "events", "/data/events.csv")
err := analytics.RegisterParquet(ctx, "logs", "/data/logs.parquet")
err := analytics.RegisterCore(ctx, "users_table", "users")

// Engine configuration
err := analytics.SetOptions(ctx, map[string]any{
    "parallel_workers":   8,
    "max_memory_mb":      4096,
    "enable_query_cache": true,
})

// Cache management
stats, err := analytics.CacheStats(ctx)
err := analytics.CacheClear(ctx)
```

### Memory System

Akasha's multi-layered memory architecture models how intelligent agents accumulate, organize, and retrieve knowledge. Five distinct memory subsystems serve different cognitive purposes, and a hybrid retrieval mechanism searches across all of them simultaneously.

#### Top-Level Memory Operations

```go
memory := runtime.Memory()

// Hybrid retrieval across all memory types
results, err := memory.HybridRetrieval(ctx, "deployment procedures for production",
    []string{"episodic", "procedural", "resource"}, 10)

// Memory statistics
stats, err := memory.Stats(ctx)
```

#### Episodic Memory

Temporal event sequences. Each episode records a moment in time with optional embeddings for semantic search.

**Type:** `EpisodeItem` -- `ID`, `Content`, `Timestamp`, `Embedding` ([]float32), `Metadata`

```go
episodic := runtime.Memory().Episodic()

id, err := episodic.Insert(ctx, "User reported latency spike in EU region",
    "2026-02-17T14:30:00Z", map[string]any{"severity": "high"})

episode, err := episodic.Get(ctx, id)
episodes, err := episodic.Search(ctx, "latency spike", 5)
episodes, err := episodic.Range(ctx, "2026-02-01T00:00:00Z", "2026-02-17T23:59:59Z", 50)
episodes, err := episodic.Recent(ctx, 10)
err := episodic.Delete(ctx, id)
```

#### Procedural Memory

Stored workflows and executable procedures with ordered steps.

**Types:**

- `Procedure` -- `ID`, `Name`, `Description`, `Steps` ([]ProcStep), `Metadata`
- `ProcStep` -- `Order`, `Action`, `Parameters`, `Description`

```go
procedural := runtime.Memory().Procedural()

id, err := procedural.Store(ctx, "deploy-to-prod", "Production deployment procedure",
    []akasha.ProcStep{
        {Order: 1, Action: "run_tests", Description: "Run full test suite"},
        {Order: 2, Action: "build_image", Parameters: map[string]any{"tag": "latest"}},
        {Order: 3, Action: "deploy", Parameters: map[string]any{"target": "production"}},
    }, nil)

proc, err := procedural.Get(ctx, id)
proc, err := procedural.GetByName(ctx, "deploy-to-prod")
procs, err := procedural.List(ctx, 100, 0)
err := procedural.Delete(ctx, id)
```

#### Resource Memory

Binary artifact and document storage with content-type tracking and semantic search.

**Type:** `ResourceItem` -- `ID`, `Name`, `ContentType`, `Size`, `CreatedAt`, `Metadata`

```go
resource := runtime.Memory().Resource()

id, err := resource.Upload(ctx, "design-spec.pdf", "application/pdf", pdfBytes,
    map[string]any{"project": "akasha-v2"})

info, err := resource.Get(ctx, id)
content, err := resource.GetContent(ctx, id)
resources, err := resource.List(ctx, 50, 0)
resources, err := resource.Search(ctx, "design specification", 10)
err := resource.Delete(ctx, id)
```

#### Vault Memory

Encrypted key-value store for secrets, credentials, and sensitive configuration.

**Type:** `VaultEntry` -- `Key`, `Value` (any), `CreatedAt`, `UpdatedAt`, `Metadata`

```go
vault := runtime.Memory().Vault()

err := vault.Store(ctx, "db-password", "s3cr3t-p@ss", map[string]any{"env": "production"})
entry, err := vault.Get(ctx, "db-password")
keys, err := vault.ListKeys(ctx, "db-", 100)
err := vault.Delete(ctx, "db-password")
```

#### Cognitive Memory

Records of an agent's thought processes, decisions, interactions, and reasoning chains. The foundation for explainable AI and cognitive introspection.

**Type:** `ThoughtRecord` -- `ID`, `SessionID`, `Type`, `Content` (map), `Timestamp`, `Metadata`

```go
cog := runtime.Memory().Cognitive()

// Record a thought
thoughtID, err := cog.Thought(ctx, "session-001", "observation",
    map[string]any{"observation": "CPU usage trending upward"})

// Record a decision with confidence score
decisionID, err := cog.Decision(ctx, "session-001",
    "Scale horizontally by adding 2 nodes",
    "CPU trending up and request queue depth exceeding threshold",
    0.87)

// Record an interaction
interactionID, err := cog.Interaction(ctx, "session-001", "api_call",
    map[string]any{"endpoint": "/scale", "params": map[string]any{"nodes": 2}},
    map[string]any{"status": "success", "new_count": 5})

// Retrieve full session history
records, err := cog.GetSession(ctx, "session-001")

// Search cognitive records by content and type
records, err := cog.Query(ctx, "scaling decision", []string{"decision", "observation"}, 20)

// Retrieve a reasoning chain
chain, err := cog.GetReasoningChain(ctx, "chain-id-abc")
```

### Machine Learning

Register, manage, and invoke ML models directly inside Akasha. Supports ONNX and Candle frameworks with embedding generation, classification, and batch inference.

**Types:**

- `ModelInfo` -- `ID`, `Name`, `Version`, `Framework`, `InputShape`, `OutputShape`, `Metadata`, `CreatedAt`
- `InferenceResult` -- `Output` (any), `Latency` (ms), `ModelID`, `Metadata`

**Methods on `MLRuntimeClient`:**

```go
ml := runtime.ML()

// Register a model
model, err := ml.RegisterModel(ctx, "sentiment-v3", "3.0", "onnx", modelBytes,
    map[string]any{"task": "classification", "labels": []string{"positive", "negative", "neutral"}})

// Model management
model, err := ml.GetModel(ctx, "model-id")
models, err := ml.ListModels(ctx)
err := ml.DeleteModel(ctx, "model-id")
err := ml.WarmUp(ctx, "model-id")

// Single inference
result, err := ml.Infer(ctx, "model-id", map[string]any{"text": "Akasha is incredible"})
fmt.Printf("Output: %v (latency: %.1fms)\n", result.Output, result.Latency)

// Batch inference
results, err := ml.BatchInfer(ctx, "model-id", []any{
    map[string]any{"text": "Great product"},
    map[string]any{"text": "Needs improvement"},
})

// Generate embeddings
embeddings, err := ml.Embed(ctx, "embedding-model-id", []string{
    "The cat sat on the mat",
    "Akasha unifies storage and cognition",
})

// Classification
scores, err := ml.Classify(ctx, "model-id", map[string]any{"text": "I love this"})
// scores: map[string]float64{"positive": 0.93, "negative": 0.02, "neutral": 0.05}

// Runtime statistics
stats, err := ml.GetStats(ctx)
```

### Neurosymbolic Reasoning

Hybrid neural-symbolic reasoning that combines neural pattern matching with symbolic knowledge graphs. Produces explainable results with evidence trails and confidence scores, reducing hallucination and improving traceability.

**Types:**

- `ReasoningResult` -- `Answer`, `Confidence`, `Evidence` ([]Evidence), `Trace` ([]ReasonStep), `Metadata`
- `Evidence` -- `Source`, `Content`, `Relevance`, `Metadata`
- `ReasonStep` -- `Step`, `Type`, `Input`, `Output`, `Confidence`

**Methods on `NeurosymbolicRuntimeClient`:**

```go
ns := runtime.Neurosymbolic()

// Perform reasoning with optional context
result, err := ns.Reason(ctx, "What causes memory leaks in Go?",
    map[string]any{"domain": "programming", "depth": 3})
fmt.Printf("Answer: %s (confidence: %.2f)\n", result.Answer, result.Confidence)
for _, e := range result.Evidence {
    fmt.Printf("  Evidence [%.2f]: %s\n", e.Relevance, e.Content)
}

// Knowledge graph query (optionally with neural retrieval)
results, err := ns.Query(ctx, "Go memory management", true)

// Symbolic inference from premises
result, err := ns.Infer(ctx,
    []string{"All goroutines share heap memory", "Shared mutable state causes races"},
    []string{"Go uses garbage collection"})

// Knowledge management
id, err := ns.AddKnowledge(ctx, "Go", "has_feature", "garbage collection",
    map[string]any{"since": "1.0"})
triples, err := ns.QueryKnowledge(ctx, "Go", "has_feature", "")

// Explainability
steps, err := ns.Explain(ctx, "Go prevents most memory leaks", 5)

// Validation
validation, err := ns.Validate(ctx, "Go is memory-safe",
    []string{"Go has garbage collection", "Go prevents dangling pointers"})

// Statistics
stats, err := ns.GetStats(ctx)
```

### Spiking Neural Networks

Biologically-inspired spiking neural networks for temporal data processing. Supports STDP (Spike-Timing-Dependent Plasticity) training with configurable architectures.

**Types:**

- `SNNNetworkInfo` -- `ID`, `Name`, `Architecture`, `NeuronCount`, `SynapseCount`, `Config`, `CreatedAt`
- `SpikeTrainResult` -- `NetworkID`, `SpikeTrain` ([][]float64), `Timestamps`, `Duration` (ms)

**Methods on `SNNRuntimeClient`:**

```go
snn := runtime.SNN()

// Create a network
net, err := snn.CreateNetwork(ctx, "temporal-detector", "leaky-integrate-fire",
    map[string]any{"neuron_count": 1000, "synapse_density": 0.1})

// Network management
net, err := snn.GetNetwork(ctx, "network-id")
nets, err := snn.ListNetworks(ctx)
err := snn.DeleteNetwork(ctx, "network-id")

// Run a simulation
result, err := snn.Simulate(ctx, "network-id", inputSpikes, 100.0)  // 100ms duration
fmt.Printf("Spike train over %.0fms: %d output channels\n",
    result.Duration, len(result.SpikeTrain))

// Train with STDP
metrics, err := snn.Train(ctx, "network-id", trainingData, 50,
    map[string]any{"learning_rate": 0.01, "stdp_window": 20.0})

// Weight management
weights, err := snn.GetWeights(ctx, "network-id")
err := snn.SetWeights(ctx, "network-id", weights)

// Reset network state
err := snn.Reset(ctx, "network-id")

// Statistics
stats, err := snn.GetStats(ctx)
```

### Modern Hopfield Networks

Content-addressable associative memory based on Modern Hopfield Networks. Enables pattern completion from partial inputs -- store patterns and retrieve the closest match or reconstruct corrupted inputs through iterative association.

**Types:**

- `MHNNetworkInfo` -- `ID`, `Name`, `PatternDim`, `PatternCount`, `Beta`, `Config`, `CreatedAt`
- `RetrievalResult` -- `Pattern` ([]float32), `Similarity`, `PatternID`, `Metadata`

**Methods on `MHNRuntimeClient`:**

```go
mhn := runtime.MHN()

// Create a network (beta controls separation sharpness)
net, err := mhn.CreateNetwork(ctx, "concept-memory", 512, 8.0, nil)

// Network management
net, err := mhn.GetNetwork(ctx, "network-id")
nets, err := mhn.ListNetworks(ctx)
err := mhn.DeleteNetwork(ctx, "network-id")

// Store patterns with optional IDs and metadata
stored, err := mhn.StorePatterns(ctx, "network-id",
    [][]float32{pattern1, pattern2, pattern3},
    []string{"concept-a", "concept-b", "concept-c"},
    []map[string]any{{"label": "A"}, {"label": "B"}, {"label": "C"}})

// Retrieve nearest pattern
result, err := mhn.Retrieve(ctx, "network-id", queryPattern)
fmt.Printf("Best match: %s (similarity: %.4f)\n", result.PatternID, result.Similarity)

// Retrieve top-K patterns
results, err := mhn.RetrieveK(ctx, "network-id", queryPattern, 5)

// Associative recall from partial/corrupted input
result, err := mhn.Associate(ctx, "network-id", partialPattern, 10)  // 10 iterations

// Update existing patterns
err := mhn.Update(ctx, "network-id", updatedPatterns, 0.01)

// Compute energy landscape
energy, err := mhn.GetEnergy(ctx, "network-id", somePattern)

// Clear all patterns
err := mhn.Clear(ctx, "network-id")

// Statistics
stats, err := mhn.GetStats(ctx)
```

### Continual Learning

Lifelong learning framework with elastic weight consolidation to prevent catastrophic forgetting. Manage learning tasks, add training samples incrementally, consolidate knowledge, and perform experience replay.

**Types:**

- `TaskInfo` -- `ID`, `Name`, `Status`, `DatasetSize`, `Progress`, `Metrics`, `CreatedAt`
- `LearningProgress` -- `TaskID`, `Epoch`, `TotalEpoch`, `Loss`, `Metrics`

**Methods on `ContinualRuntimeClient`:**

```go
cl := runtime.Continual()

// Create a learning task
task, err := cl.CreateTask(ctx, "intent-classifier", map[string]any{
    "model_type":    "transformer",
    "learning_rate": 0.001,
    "ewc_lambda":    1000.0,  // elastic weight consolidation strength
})

// Task management
task, err := cl.GetTask(ctx, "task-id")
tasks, err := cl.ListTasks(ctx)
err := cl.DeleteTask(ctx, "task-id")

// Incrementally add training samples
added, err := cl.AddSamples(ctx, "task-id", []map[string]any{
    {"input": "Book a flight to Tokyo", "label": "travel_booking"},
    {"input": "Check my account balance", "label": "account_query"},
})

// Train for N epochs
progress, err := cl.Train(ctx, "task-id", 10, nil)
fmt.Printf("Epoch %d/%d, loss: %.4f\n", progress.Epoch, progress.TotalEpoch, progress.Loss)

// Monitor training progress
progress, err := cl.GetProgress(ctx, "task-id")

// Consolidate to prevent forgetting previous tasks
consolidation, err := cl.Consolidate(ctx, "task-id")

// Experience replay (rehearse past samples)
replay, err := cl.Replay(ctx, "task-id", 100)

// Evaluate on test data
result, err := cl.Evaluate(ctx, "task-id", []map[string]any{
    {"input": "Cancel my reservation", "label": "travel_booking"},
})

// Export trained model
modelBytes, err := cl.ExportModel(ctx, "task-id", "onnx")

// Statistics
stats, err := cl.GetStats(ctx)
```

---

## Error Handling

All API errors are returned as `*akasha.Error` values implementing the standard `error` interface. The error type provides structured access to HTTP status codes and convenience methods for common failure categories.

```go
type Error struct {
    Code    int    `json:"code"`
    Message string `json:"message"`
    Details string `json:"details,omitempty"`
}
```

**Convenience methods:**

| Method | Condition |
|--------|-----------|
| `IsNotFound()` | HTTP 404 |
| `IsUnauthorized()` | HTTP 401 |
| `IsForbidden()` | HTTP 403 |
| `IsConflict()` | HTTP 409 |
| `IsRateLimit()` | HTTP 429 |
| `IsServerError()` | HTTP 5xx |

**Example: type-asserting API errors**

```go
item, err := runtime.KV().Get(ctx, "nonexistent-key")
if err != nil {
    var apiErr *akasha.Error
    if errors.As(err, &apiErr) {
        switch {
        case apiErr.IsNotFound():
            log.Println("Key does not exist")
        case apiErr.IsUnauthorized():
            log.Println("Invalid or expired API key")
        case apiErr.IsRateLimit():
            log.Println("Rate limited -- back off and retry")
        case apiErr.IsServerError():
            log.Printf("Server error: %s", apiErr.Message)
        default:
            log.Printf("API error %d: %s", apiErr.Code, apiErr.Message)
        }
    } else {
        // Network error, timeout, etc.
        log.Printf("Request failed: %v", err)
    }
}
```

---

## Authentication

The SDK authenticates using Bearer tokens passed via the `Authorization` header. Provide your API key when constructing the client:

```go
// Simple API key authentication
client := akasha.NewClient("https://api.akasha.ai", "ak_live_xxxxxxxxxxxxxxxx")

// JWT authentication (same mechanism -- pass the JWT as the API key)
client := akasha.NewClient("https://api.akasha.ai", jwtToken)
```

For multi-tenant or agent-scoped access, set the namespace headers through `Config`:

```go
client := akasha.NewClientWithConfig(akasha.Config{
    BaseURL:     "https://api.akasha.ai",
    APIKey:      "ak_live_xxxxxxxxxxxxxxxx",
    TenantID:    "tenant-abc",
    AgentID:     "agent-planner-01",
    ReservoirID: "reservoir-main",
    DataspaceID: "dataspace-prod",
})
```

These headers are automatically sent on every request, ensuring proper isolation and audit trail attribution across all operations.

---

## Batch Operations

Several subsystems support batch operations for throughput-critical workloads:

**KV batch read/write:**

```go
// Write multiple keys atomically
err := kv.MSet(ctx, []akasha.KVItem{
    {Key: "k1", Value: "v1"},
    {Key: "k2", Value: "v2"},
    {Key: "k3", Value: "v3"},
})

// Read multiple keys in one round-trip
items, err := kv.MGet(ctx, []string{"k1", "k2", "k3"})
```

**Vector batch insert:**

```go
added, err := vec.Add(ctx, "index", vectors, ids, metadataSlice)
```

**MHN batch pattern storage:**

```go
stored, err := mhn.StorePatterns(ctx, "net-id", patterns, ids, metadataSlice)
```

**ML batch inference:**

```go
results, err := ml.BatchInfer(ctx, "model-id", inputs)
```

**Continual learning batch sample ingestion:**

```go
added, err := cl.AddSamples(ctx, "task-id", samples)
```

---

## Advanced Usage

### Transactions

Wrap multiple core operations in an ACID transaction:

```go
core := runtime.Core()

tx, err := core.BeginTransaction(ctx)
if err != nil {
    log.Fatal(err)
}

// Perform operations within the transaction scope
_, err = core.Store(ctx, "accounts", map[string]any{"id": "a1", "balance": 900})
if err != nil {
    core.AbortTransaction(ctx, tx.TxID)
    log.Fatal(err)
}

_, err = core.Store(ctx, "accounts", map[string]any{"id": "a2", "balance": 1100})
if err != nil {
    core.AbortTransaction(ctx, tx.TxID)
    log.Fatal(err)
}

err = core.CommitTransaction(ctx, tx.TxID)
if err != nil {
    log.Fatal(err)
}
```

### Cursor-Based Pagination

Scan large key ranges without loading everything into memory:

```go
var allItems []akasha.KVItem
cursor := ""

for {
    result, err := kv.Scan(ctx, "logs:", cursor, 500)
    if err != nil {
        log.Fatal(err)
    }
    allItems = append(allItems, result.Items...)
    if !result.HasMore {
        break
    }
    cursor = result.Cursor
}
```

### Hybrid Memory Retrieval

Search across episodic, procedural, resource, vault, and cognitive memory simultaneously:

```go
results, err := runtime.Memory().HybridRetrieval(ctx,
    "How to handle database migration failures",
    []string{"episodic", "procedural", "resource"},
    10,
)
```

### Multi-Instance Topology

A single `Client` can connect to multiple Akasha instances simultaneously:

```go
client := akasha.NewClient("https://api.akasha.ai", apiKey)

primary := client.Runtime("https://us-east.akasha.ai")
replica := client.Runtime("https://eu-west.akasha.ai")
analyticsNode := client.Runtime("https://analytics.akasha.ai")

// Route reads to replica, writes to primary
item, _ := replica.KV().Get(ctx, "key")
primary.KV().Set(ctx, "key", newValue, nil)

// Heavy analytics queries on dedicated instance
rows, _ := analyticsNode.Analytics().SQL(ctx, "SELECT ...")
```

### Context Deadlines and Cancellation

All methods accept `context.Context` for timeout and cancellation control:

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

item, err := runtime.KV().Get(ctx, "key")
if err != nil {
    // may be context.DeadlineExceeded
}
```

---

## Dependencies

| Module | Purpose |
|--------|---------|
| `github.com/google/uuid` | UUID generation |

The SDK has a deliberately minimal dependency footprint, relying only on the Go standard library (`net/http`, `encoding/json`, `context`, etc.) plus a single UUID package.

---

## Related Tools

| Tool | Description |
|------|-------------|
| `cogs` | Minds CLI -- command-line operations for Akasha |
| `mind` | Minds TUI -- interactive terminal interface |
| `akasha` | Akasha Daemon -- background cognitive engine |

## Links

- [Minds Platform](https://minds.sh)
- [Akasha Engine Documentation](https://docs.akasha.ooo)
- [GitHub Repository](https://github.com/l1feai/minds-go-sdk)

## License

MIT OR Apache-2.0
