package minds

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"
)

// Memory is one memory as Minds returns it.
type Memory struct {
	ID        string    `json:"id"`
	Content   string    `json:"content"`
	Timestamp time.Time `json:"timestamp"`
	EventType string    `json:"event_type"`
	Summary   *string   `json:"summary,omitempty"`
	Tags      []string  `json:"tags"`
}

// RememberOptions are optional fields for Remember.
type RememberOptions struct {
	Mind      string    // default: the client's Mind
	EventID   string    // your own event UUID; default a new one
	Timestamp time.Time // when it happened; default now
	Type      string    // Conversation, Decision, Knowledge, ...
	Summary   string
	Tags      []string // up to 16, each 1-80 characters
}

// Remembered is what Remember returns.
type Remembered struct {
	ID      string // storage id, for GetMemory / UpdateMemory
	EventID string
	Mind    string
}

// RecallOptions filter Recall.
type RecallOptions struct {
	Mind  string
	Limit int // 1-100, default 10
	Tags  []string
	Since time.Time
	Until time.Time // point-in-time recall
}

// InstanceClient works with the data and memory inside a Mind.
type InstanceClient struct{ *Client }

// NewInstanceClient returns a client for data and memory.
func NewInstanceClient(o Options) *InstanceClient { return &InstanceClient{NewClient(o)} }

func (c *InstanceClient) mindOr(m string) (string, error) {
	if m == "" {
		m = c.mind
	}
	if m == "" {
		return "", &Error{Code: "MIND_REQUIRED", Message: "no Mind given: pass one or set MINDS_MIND_ID (AccountClient.ListMinds shows yours)"}
	}
	return m, nil
}

// Remember stores one memory.
func (c *InstanceClient) Remember(ctx context.Context, content string, o *RememberOptions) (*Remembered, error) {
	if o == nil {
		o = &RememberOptions{}
	}
	mind, err := c.mindOr(o.Mind)
	if err != nil {
		return nil, err
	}
	ev := map[string]any{"id": firstNonEmpty(o.EventID, NewUUID()), "content": content}
	ts := o.Timestamp
	if ts.IsZero() {
		ts = time.Now().UTC()
	}
	ev["timestamp"] = ts.Format(time.RFC3339Nano)
	if o.Type != "" {
		ev["event_type"] = o.Type
	}
	if o.Summary != "" {
		ev["summary"] = o.Summary
	}
	if len(o.Tags) > 0 {
		ev["tags"] = o.Tags
	}
	var out struct {
		ID string `json:"id"`
	}
	if err := c.Call(ctx, "minds_insertEpisodicMemory", CallInput{Query: url.Values{"mind": {mind}}, Body: map[string]any{"event": ev}}, &out); err != nil {
		return nil, err
	}
	return &Remembered{ID: out.ID, EventID: ev["id"].(string), Mind: mind}, nil
}

// Recall returns the memories that best match query, most relevant first.
func (c *InstanceClient) Recall(ctx context.Context, query string, o *RecallOptions) ([]Memory, error) {
	if o == nil {
		o = &RecallOptions{}
	}
	mind, err := c.mindOr(o.Mind)
	if err != nil {
		return nil, err
	}
	limit := o.Limit
	if limit <= 0 {
		limit = 10
	}
	limit = min(limit, 100)
	filtered := len(o.Tags) > 0 || !o.Since.IsZero() || !o.Until.IsZero()
	ask := limit
	if filtered {
		ask = 100
	}
	if r := []rune(query); len(r) > 1000 {
		query = string(r[:1000])
	}
	var rows []Memory
	if err := c.Call(ctx, "minds_searchMemory", CallInput{Query: url.Values{"mind": {mind}}, Body: map[string]any{"text": query, "limit": ask}}, &rows); err != nil {
		return nil, err
	}
	out := rows[:0]
	for _, m := range rows {
		if !hasAll(m.Tags, o.Tags) || (!o.Since.IsZero() && m.Timestamp.Before(o.Since)) || (!o.Until.IsZero() && m.Timestamp.After(o.Until)) {
			continue
		}
		out = append(out, m)
		if len(out) == limit {
			break
		}
	}
	return out, nil
}

// Context formats Recall as dated lines a model can cite.
func (c *InstanceClient) Context(ctx context.Context, query string, o *RecallOptions) (string, error) {
	rows, err := c.Recall(ctx, query, o)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	for i, m := range rows {
		meta := strings.Join(append([]string{m.EventType}, m.Tags...), "; ")
		fmt.Fprintf(&b, "[%d] %s (%s) %s\n", i+1, m.Timestamp.Format("2006-01-02"), meta, strings.Join(strings.Fields(m.Content), " "))
	}
	return strings.TrimRight(b.String(), "\n"), nil
}

// GetMemory reads one memory by storage id.
func (c *InstanceClient) GetMemory(ctx context.Context, storageID, mind string) (*Memory, error) {
	m, err := c.mindOr(mind)
	if err != nil {
		return nil, err
	}
	// The API wraps one memory as {"item": {...}} (Minds.ReadMemory).
	var out struct {
		Item Memory `json:"item"`
	}
	if err := c.Call(ctx, "minds_getEpisodicMemory", CallInput{Path: map[string]string{"storage_id": storageID}, Query: url.Values{"mind": {m}}}, &out); err != nil {
		return nil, err
	}
	return &out.Item, nil
}

// UpdateMemory replaces a memory's content in place (same storage id, other metadata kept).
func (c *InstanceClient) UpdateMemory(ctx context.Context, storageID, content, mind string) error {
	m, err := c.mindOr(mind)
	if err != nil {
		return err
	}
	// The API wants event_id equal to the storage id (409 EVENT_ID_MISMATCH otherwise).
	return c.Call(ctx, "minds_updateEpisodicMemory", CallInput{Path: map[string]string{"storage_id": storageID}, Query: url.Values{"mind": {m}},
		Body: map[string]any{"event_id": storageID, "content": content}}, nil)
}

// Get reads a record by key from a key-value keyspace (needs the kv engine, always on).
func (c *InstanceClient) Get(ctx context.Context, keyspace, id string, out any) error {
	return c.Call(ctx, "minds_engineKeyValueGetKeyspaceId", CallInput{Path: map[string]string{"keyspace": keyspace, "id": id}}, out)
}

// Put writes a record to a keyspace.
func (c *InstanceClient) Put(ctx context.Context, keyspace string, record any, out any) error {
	return c.Call(ctx, "minds_engineKeyValuePostKeyspace", CallInput{Path: map[string]string{"keyspace": keyspace}, Body: record}, out)
}

// SQL analyzes stored data with SQL (needs the analytics engine on the Mind).
func (c *InstanceClient) SQL(ctx context.Context, sql string, out any) error {
	return c.Call(ctx, "minds_engineAnalyticsPostAnalyticsSql", CallInput{Body: map[string]any{"sql": sql}}, out)
}

// Graph follows relationships with a Cypher query (needs the graph engine on the Mind).
func (c *InstanceClient) Graph(ctx context.Context, query string, out any) error {
	return c.Call(ctx, "minds_engineKnowledgeGraphPostGraphCypher", CallInput{Body: map[string]any{"query": query}}, out)
}

// InferRequest asks a model configured on the Mind for predictions, classifications or embeddings.
// Several Payloads make a batch.
type InferRequest struct {
	TenantID   string `json:"tenant_id"`
	Payloads   []any  `json:"payloads,omitempty"`
	Config     any    `json:"config,omitempty"`
	Priority   any    `json:"priority,omitempty"`
	DeadlineMS int    `json:"deadline_ms,omitempty"`
}

// Infer runs a model on the Mind (needs the inference engine).
func (c *InstanceClient) Infer(ctx context.Context, modelID string, r InferRequest, out any) error {
	return c.Call(ctx, "minds_engineInferencePostInferenceModelId", CallInput{Path: map[string]string{"model_id": modelID}, Body: r}, out)
}

// InferenceJob reads a batch inference job.
func (c *InstanceClient) InferenceJob(ctx context.Context, jobID string, out any) error {
	return c.Call(ctx, "minds_engineInferenceGetInferenceJobsJobId", CallInput{Path: map[string]string{"job_id": jobID}}, out)
}

func hasAll(have, want []string) bool {
	for _, w := range want {
		found := false
		for _, h := range have {
			if h == w {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}
