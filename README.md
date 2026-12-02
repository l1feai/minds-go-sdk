# Minds Go SDK

Go client for [Minds](https://one.ml/oneos/minds), the OneOS memory service. It calls the public OneOS API gateway (`https://os.one.ml/api`) with an organization API key, the same path every developer gets. No dependencies outside the standard library; Go 1.21+.

```bash
go get github.com/l1feai/minds-go-sdk
```

```go
import minds "github.com/l1feai/minds-go-sdk"

inst := minds.NewInstanceClient(minds.Options{}) // MINDS_API_KEY, MINDS_MIND_ID
r, err := inst.Remember(ctx, "Riley prefers email", &minds.RememberOptions{Tags: []string{"riley"}})
rows, err := inst.Recall(ctx, "how should I contact Riley?", nil)
```

**Instance client: data and memory.** `Remember`, `Recall` (tags, since/until for point-in-time), `Context`, `GetMemory`, `UpdateMemory`; read a record by key with `Get` / `Put`; analyze stored data with `SQL`; follow relationships with `Graph` (Cypher); ask models configured on the Mind for predictions, classifications or embeddings with `Infer` (several payloads make a batch) and `InferenceJob`.

**Account client: administration.** `ListMinds`, `GetMind`, `CreateMind` (reads the creation context for you; `Wait` polls until ready), `ResumeMind`, `StopMind`, `DeleteMind`, `ResizeMind`, `Usage`, `Profiles`.

**Every operation.** `client.Call(ctx, "<operation id>", minds.CallInput{...}, &out)` reaches all Minds operations; `minds.Operations("graph cypher")` lists them.

Errors are `*minds.Error` with the API's own `Code` (for example `MIND_NOT_READY`, `SCOPE_MISSING`, `MIND_DELETE_NOT_OWNER`) and request id; `minds.IsCode(err, "...")` checks one.

TypeScript, Python, the `minds` CLI, MCP servers and editor plugins: [l1felabs/minds-sdk](https://github.com/l1felabs/minds-sdk).

Apache-2.0. © L1fe AI, Inc.
