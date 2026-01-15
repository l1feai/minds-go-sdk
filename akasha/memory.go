package akasha

import (
	"context"
	"encoding/json"
	"net/url"
)

// MemoryRuntimeClient provides memory operations.
type MemoryRuntimeClient struct {
	runtime *RuntimeClient
}

// Episodic returns a client for episodic memory.
func (c *MemoryRuntimeClient) Episodic() *EpisodicMemoryClient {
	return &EpisodicMemoryClient{runtime: c.runtime}
}

// Procedural returns a client for procedural memory.
func (c *MemoryRuntimeClient) Procedural() *ProceduralMemoryClient {
	return &ProceduralMemoryClient{runtime: c.runtime}
}

// Resource returns a client for resource memory.
func (c *MemoryRuntimeClient) Resource() *ResourceMemoryClient {
	return &ResourceMemoryClient{runtime: c.runtime}
}

// Vault returns a client for vault memory.
func (c *MemoryRuntimeClient) Vault() *VaultMemoryClient {
	return &VaultMemoryClient{runtime: c.runtime}
}

// Cognitive returns a client for cognitive memory.
func (c *MemoryRuntimeClient) Cognitive() *CognitiveMemoryClient {
	return &CognitiveMemoryClient{runtime: c.runtime}
}

// HybridRetrieval performs hybrid retrieval across memory types.
func (c *MemoryRuntimeClient) HybridRetrieval(ctx context.Context, query string, memoryTypes []string, limit int) ([]map[string]any, error) {
	req := map[string]any{"query": query, "limit": limit}
	if memoryTypes != nil {
		req["memory_types"] = memoryTypes
	}
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/memory/hybrid", req)
	if err != nil {
		return nil, err
	}
	var result struct {
		Results []map[string]any `json:"results"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return result.Results, nil
}

// Stats returns memory statistics.
func (c *MemoryRuntimeClient) Stats(ctx context.Context) (map[string]any, error) {
	resp, err := c.runtime.doRequest(ctx, "GET", "/v1/memory/stats", nil)
	if err != nil {
		return nil, err
	}
	var result map[string]any
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ===========================================
// Episodic Memory Client
// ===========================================

// EpisodicMemoryClient provides episodic memory operations.
type EpisodicMemoryClient struct {
	runtime *RuntimeClient
}

// EpisodeItem represents an episodic memory item.
type EpisodeItem struct {
	ID        string         `json:"id"`
	Content   string         `json:"content"`
	Timestamp string         `json:"timestamp"`
	Embedding []float32      `json:"embedding,omitempty"`
	Metadata  map[string]any `json:"metadata,omitempty"`
}

// Insert adds an episodic memory.
func (c *EpisodicMemoryClient) Insert(ctx context.Context, content string, timestamp string, metadata map[string]any) (string, error) {
	req := map[string]any{"content": content, "timestamp": timestamp}
	if metadata != nil {
		req["metadata"] = metadata
	}
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/memory/episodic", req)
	if err != nil {
		return "", err
	}
	var result struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return "", err
	}
	return result.ID, nil
}

// Get retrieves an episodic memory by ID.
func (c *EpisodicMemoryClient) Get(ctx context.Context, id string) (*EpisodeItem, error) {
	resp, err := c.runtime.doRequest(ctx, "GET", "/v1/memory/episodic/"+url.PathEscape(id), nil)
	if err != nil {
		return nil, err
	}
	var result EpisodeItem
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Search searches episodic memories.
func (c *EpisodicMemoryClient) Search(ctx context.Context, query string, limit int) ([]EpisodeItem, error) {
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/memory/episodic/search", map[string]any{
		"query": query,
		"limit": limit,
	})
	if err != nil {
		return nil, err
	}
	var result struct {
		Episodes []EpisodeItem `json:"episodes"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return result.Episodes, nil
}

// Range retrieves episodes in a time range.
func (c *EpisodicMemoryClient) Range(ctx context.Context, startTime, endTime string, limit int) ([]EpisodeItem, error) {
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/memory/episodic/range", map[string]any{
		"start_time": startTime,
		"end_time":   endTime,
		"limit":      limit,
	})
	if err != nil {
		return nil, err
	}
	var result struct {
		Episodes []EpisodeItem `json:"episodes"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return result.Episodes, nil
}

// Recent retrieves recent episodes.
func (c *EpisodicMemoryClient) Recent(ctx context.Context, limit int) ([]EpisodeItem, error) {
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/memory/episodic/recent", map[string]any{
		"limit": limit,
	})
	if err != nil {
		return nil, err
	}
	var result struct {
		Episodes []EpisodeItem `json:"episodes"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return result.Episodes, nil
}

// Delete removes an episodic memory.
func (c *EpisodicMemoryClient) Delete(ctx context.Context, id string) error {
	_, err := c.runtime.doRequest(ctx, "DELETE", "/v1/memory/episodic/"+url.PathEscape(id), nil)
	return err
}

// ===========================================
// Procedural Memory Client
// ===========================================

// ProceduralMemoryClient provides procedural memory operations.
type ProceduralMemoryClient struct {
	runtime *RuntimeClient
}

// Procedure represents a stored procedure.
type Procedure struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Description string         `json:"description,omitempty"`
	Steps       []ProcStep     `json:"steps"`
	Metadata    map[string]any `json:"metadata,omitempty"`
}

// ProcStep represents a procedure step.
type ProcStep struct {
	Order       int            `json:"order"`
	Action      string         `json:"action"`
	Parameters  map[string]any `json:"parameters,omitempty"`
	Description string         `json:"description,omitempty"`
}

// Store stores a procedure.
func (c *ProceduralMemoryClient) Store(ctx context.Context, name, description string, steps []ProcStep, metadata map[string]any) (string, error) {
	req := map[string]any{
		"name":        name,
		"description": description,
		"steps":       steps,
	}
	if metadata != nil {
		req["metadata"] = metadata
	}
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/memory/procedural", req)
	if err != nil {
		return "", err
	}
	var result struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return "", err
	}
	return result.ID, nil
}

// Get retrieves a procedure by ID.
func (c *ProceduralMemoryClient) Get(ctx context.Context, id string) (*Procedure, error) {
	resp, err := c.runtime.doRequest(ctx, "GET", "/v1/memory/procedural/"+url.PathEscape(id), nil)
	if err != nil {
		return nil, err
	}
	var result Procedure
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetByName retrieves a procedure by name.
func (c *ProceduralMemoryClient) GetByName(ctx context.Context, name string) (*Procedure, error) {
	resp, err := c.runtime.doRequest(ctx, "GET", "/v1/memory/procedural/by-name/"+url.PathEscape(name), nil)
	if err != nil {
		return nil, err
	}
	var result Procedure
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// List lists all procedures.
func (c *ProceduralMemoryClient) List(ctx context.Context, limit, offset int) ([]Procedure, error) {
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/memory/procedural/list", map[string]any{
		"limit":  limit,
		"offset": offset,
	})
	if err != nil {
		return nil, err
	}
	var result struct {
		Procedures []Procedure `json:"procedures"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return result.Procedures, nil
}

// Delete removes a procedure.
func (c *ProceduralMemoryClient) Delete(ctx context.Context, id string) error {
	_, err := c.runtime.doRequest(ctx, "DELETE", "/v1/memory/procedural/"+url.PathEscape(id), nil)
	return err
}

// ===========================================
// Resource Memory Client
// ===========================================

// ResourceMemoryClient provides resource memory operations.
type ResourceMemoryClient struct {
	runtime *RuntimeClient
}

// ResourceItem represents a resource.
type ResourceItem struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	ContentType string         `json:"content_type"`
	Size        int64          `json:"size"`
	CreatedAt   string         `json:"created_at"`
	Metadata    map[string]any `json:"metadata,omitempty"`
}

// Upload uploads a resource.
func (c *ResourceMemoryClient) Upload(ctx context.Context, name, contentType string, content []byte, metadata map[string]any) (string, error) {
	req := map[string]any{
		"name":         name,
		"content_type": contentType,
		"content":      content,
	}
	if metadata != nil {
		req["metadata"] = metadata
	}
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/memory/resource", req)
	if err != nil {
		return "", err
	}
	var result struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return "", err
	}
	return result.ID, nil
}

// Get retrieves a resource by ID.
func (c *ResourceMemoryClient) Get(ctx context.Context, id string) (*ResourceItem, error) {
	resp, err := c.runtime.doRequest(ctx, "GET", "/v1/memory/resource/"+url.PathEscape(id), nil)
	if err != nil {
		return nil, err
	}
	var result ResourceItem
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetContent retrieves resource content.
func (c *ResourceMemoryClient) GetContent(ctx context.Context, id string) ([]byte, error) {
	return c.runtime.doRequest(ctx, "GET", "/v1/memory/resource/"+url.PathEscape(id)+"/content", nil)
}

// List lists resources.
func (c *ResourceMemoryClient) List(ctx context.Context, limit, offset int) ([]ResourceItem, error) {
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/memory/resource/list", map[string]any{
		"limit":  limit,
		"offset": offset,
	})
	if err != nil {
		return nil, err
	}
	var result struct {
		Resources []ResourceItem `json:"resources"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return result.Resources, nil
}

// Search searches resources.
func (c *ResourceMemoryClient) Search(ctx context.Context, query string, limit int) ([]ResourceItem, error) {
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/memory/resource/search", map[string]any{
		"query": query,
		"limit": limit,
	})
	if err != nil {
		return nil, err
	}
	var result struct {
		Resources []ResourceItem `json:"resources"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return result.Resources, nil
}

// Delete removes a resource.
func (c *ResourceMemoryClient) Delete(ctx context.Context, id string) error {
	_, err := c.runtime.doRequest(ctx, "DELETE", "/v1/memory/resource/"+url.PathEscape(id), nil)
	return err
}

// ===========================================
// Vault Memory Client
// ===========================================

// VaultMemoryClient provides vault memory operations.
type VaultMemoryClient struct {
	runtime *RuntimeClient
}

// VaultEntry represents a vault entry.
type VaultEntry struct {
	Key       string         `json:"key"`
	Value     any            `json:"value"`
	CreatedAt string         `json:"created_at"`
	UpdatedAt string         `json:"updated_at"`
	Metadata  map[string]any `json:"metadata,omitempty"`
}

// Store stores a vault entry.
func (c *VaultMemoryClient) Store(ctx context.Context, key string, value any, metadata map[string]any) error {
	req := map[string]any{"key": key, "value": value}
	if metadata != nil {
		req["metadata"] = metadata
	}
	_, err := c.runtime.doRequest(ctx, "POST", "/v1/memory/vault", req)
	return err
}

// Get retrieves a vault entry.
func (c *VaultMemoryClient) Get(ctx context.Context, key string) (*VaultEntry, error) {
	resp, err := c.runtime.doRequest(ctx, "GET", "/v1/memory/vault/"+url.PathEscape(key), nil)
	if err != nil {
		return nil, err
	}
	var result VaultEntry
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ListKeys lists vault keys.
func (c *VaultMemoryClient) ListKeys(ctx context.Context, prefix string, limit int) ([]string, error) {
	req := map[string]any{"limit": limit}
	if prefix != "" {
		req["prefix"] = prefix
	}
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/memory/vault/keys", req)
	if err != nil {
		return nil, err
	}
	var result struct {
		Keys []string `json:"keys"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return result.Keys, nil
}

// Delete removes a vault entry.
func (c *VaultMemoryClient) Delete(ctx context.Context, key string) error {
	_, err := c.runtime.doRequest(ctx, "DELETE", "/v1/memory/vault/"+url.PathEscape(key), nil)
	return err
}

// ===========================================
// Cognitive Memory Client
// ===========================================

// CognitiveMemoryClient provides cognitive memory operations.
type CognitiveMemoryClient struct {
	runtime *RuntimeClient
}

// ThoughtRecord represents a thought record.
type ThoughtRecord struct {
	ID        string         `json:"id"`
	SessionID string         `json:"session_id"`
	Type      string         `json:"type"`
	Content   map[string]any `json:"content"`
	Timestamp string         `json:"timestamp"`
	Metadata  map[string]any `json:"metadata,omitempty"`
}

// Thought records a thought.
func (c *CognitiveMemoryClient) Thought(ctx context.Context, sessionID, thoughtType string, content map[string]any) (string, error) {
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/memory/cognitive/thought", map[string]any{
		"session_id": sessionID,
		"type":       thoughtType,
		"content":    content,
	})
	if err != nil {
		return "", err
	}
	var result struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return "", err
	}
	return result.ID, nil
}

// Decision records a decision.
func (c *CognitiveMemoryClient) Decision(ctx context.Context, sessionID, decision string, reasoning string, confidence float64) (string, error) {
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/memory/cognitive/decision", map[string]any{
		"session_id": sessionID,
		"decision":   decision,
		"reasoning":  reasoning,
		"confidence": confidence,
	})
	if err != nil {
		return "", err
	}
	var result struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return "", err
	}
	return result.ID, nil
}

// Interaction records an interaction.
func (c *CognitiveMemoryClient) Interaction(ctx context.Context, sessionID, interactionType string, input, output map[string]any) (string, error) {
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/memory/cognitive/interaction", map[string]any{
		"session_id": sessionID,
		"type":       interactionType,
		"input":      input,
		"output":     output,
	})
	if err != nil {
		return "", err
	}
	var result struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return "", err
	}
	return result.ID, nil
}

// GetSession retrieves all records for a session.
func (c *CognitiveMemoryClient) GetSession(ctx context.Context, sessionID string) ([]ThoughtRecord, error) {
	resp, err := c.runtime.doRequest(ctx, "GET", "/v1/memory/cognitive/session/"+url.PathEscape(sessionID), nil)
	if err != nil {
		return nil, err
	}
	var result struct {
		Records []ThoughtRecord `json:"records"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return result.Records, nil
}

// Query queries cognitive memories.
func (c *CognitiveMemoryClient) Query(ctx context.Context, query string, types []string, limit int) ([]ThoughtRecord, error) {
	req := map[string]any{"query": query, "limit": limit}
	if types != nil {
		req["types"] = types
	}
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/memory/cognitive/query", req)
	if err != nil {
		return nil, err
	}
	var result struct {
		Records []ThoughtRecord `json:"records"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return result.Records, nil
}

// GetReasoningChain retrieves a reasoning chain.
func (c *CognitiveMemoryClient) GetReasoningChain(ctx context.Context, chainID string) ([]ThoughtRecord, error) {
	resp, err := c.runtime.doRequest(ctx, "GET", "/v1/memory/cognitive/chain/"+url.PathEscape(chainID), nil)
	if err != nil {
		return nil, err
	}
	var result struct {
		Records []ThoughtRecord `json:"records"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return result.Records, nil
}
