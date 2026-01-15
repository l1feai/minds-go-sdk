# Minds Go SDK

The official Minds Go SDK for the Akasha Cognitive Engine, providing unified access to memory, graph, ML, and cognitive capabilities.

## Installation

```bash
go get github.com/l1feai/minds-go-sdk
```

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
    client := akasha.NewClient(akasha.Config{
        ControlPlaneURL: "https://api.akasha.ai",
        APIKey:          "your-api-key",
        TenantID:        "your-tenant-id",
    })

    ctx := context.Background()

    // Control Plane: List tenants
    tenants, err := client.ControlPlane().Tenants().List(ctx)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Found %d tenants\n", len(tenants))

    // Runtime: Connect to an instance
    runtime := client.Runtime("https://your-instance.akasha.ai")

    // Key-Value operations
    kv := runtime.KV()
    version, err := kv.Set(ctx, "user:123", map[string]any{
        "name":  "Alice",
        "email": "alice@example.com",
    }, nil)
    if err != nil {
        log.Fatal(err)
    }
    fmt.Printf("Stored with version: %d\n", version)
}
```

## API Coverage

### Control Plane APIs

- **Tenants**: List, Get, Create, Update, Delete, Start, Stop
- **Backups**: List, Create, Get, Delete, Restore
- **Monitoring**: Health, Usage, Metrics

### Runtime APIs

- **Core**: Stats, Keyspaces (CRUD), Store, Get, Delete, Query, TextSearch, Transactions
- **KV**: Get, Set, Delete, Exists, Scan, MGet, MSet, Incr, SetEx
- **Graph**: Cypher, TextSearch, PropertyIndex, PageRank, ShortestPath, ConnectedComponents
- **Vector**: CreateIndex, ListIndices, DeleteIndex, Add, Search, DeleteVectors, GetStats
- **Analytics**: SQL, RegisterCSV, RegisterParquet, RegisterCore, SetOptions, CacheStats
- **Memory**: Episodic, Procedural, Resource, Vault, Cognitive sub-clients
- **ML**: RegisterModel, Infer, BatchInfer, Embed, Classify, WarmUp
- **SNN**: CreateNetwork, Simulate, Train, GetWeights, SetWeights, Reset
- **Neurosymbolic**: Reason, Query, Infer, AddKnowledge, QueryKnowledge, Explain
- **Continual**: CreateTask, AddSamples, Train, Consolidate, Replay, ExportModel
- **MHN**: CreateNetwork, StorePatterns, Retrieve, RetrieveK, Associate, GetEnergy

## Related Tools

| Tool | Description |
|------|-------------|
| `cogs` | Minds CLI - Command-line operations |
| `mind` | Minds TUI - Interactive terminal interface |
| `akasha` | Akasha Daemon - Background cognitive engine |

## Links

- [Minds Platform](https://minds.sh)
- [Akasha Engine Documentation](https://docs.akasha.ooo)
- [GitHub Repository](https://github.com/l1feai/minds-go-sdk)

## License

MIT OR Apache-2.0
