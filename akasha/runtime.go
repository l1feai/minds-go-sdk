package akasha

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

// RuntimeClient provides access to Akasha instance Runtime APIs.
type RuntimeClient struct {
	baseURL    string
	token      string
	httpClient *http.Client
	namespace  Config
}

// Core returns a client for core storage operations.
func (c *RuntimeClient) Core() *CoreRuntimeClient {
	return &CoreRuntimeClient{runtime: c}
}

// KV returns a client for key-value operations.
func (c *RuntimeClient) KV() *KVClient {
	return &KVClient{runtime: c}
}

// Graph returns a client for graph operations.
func (c *RuntimeClient) Graph() *GraphRuntimeClient {
	return &GraphRuntimeClient{runtime: c}
}

// Vector returns a client for vector operations.
func (c *RuntimeClient) Vector() *VectorRuntimeClient {
	return &VectorRuntimeClient{runtime: c}
}

// Analytics returns a client for analytics operations.
func (c *RuntimeClient) Analytics() *AnalyticsRuntimeClient {
	return &AnalyticsRuntimeClient{runtime: c}
}

// Memory returns a client for memory operations.
func (c *RuntimeClient) Memory() *MemoryRuntimeClient {
	return &MemoryRuntimeClient{runtime: c}
}

// ML returns a client for ML operations.
func (c *RuntimeClient) ML() *MLRuntimeClient {
	return &MLRuntimeClient{runtime: c}
}

// SNN returns a client for spiking neural network operations.
func (c *RuntimeClient) SNN() *SNNRuntimeClient {
	return &SNNRuntimeClient{runtime: c}
}

// Neurosymbolic returns a client for neurosymbolic operations.
func (c *RuntimeClient) Neurosymbolic() *NeurosymbolicRuntimeClient {
	return &NeurosymbolicRuntimeClient{runtime: c}
}

// Continual returns a client for continual learning operations.
func (c *RuntimeClient) Continual() *ContinualRuntimeClient {
	return &ContinualRuntimeClient{runtime: c}
}

// MHN returns a client for Modern Hopfield Network operations.
func (c *RuntimeClient) MHN() *MHNRuntimeClient {
	return &MHNRuntimeClient{runtime: c}
}

// doRequest performs an HTTP request to the runtime.
func (c *RuntimeClient) doRequest(ctx context.Context, method, path string, body any) ([]byte, error) {
	reqURL := c.baseURL + path

	var reqBody io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshal request: %w", err)
		}
		reqBody = bytes.NewReader(data)
	}

	req, err := http.NewRequestWithContext(ctx, method, reqURL, reqBody)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	if c.namespace.TenantID != "" {
		req.Header.Set("X-Akasha-Tenant", c.namespace.TenantID)
	}
	if c.namespace.ReservoirID != "" {
		req.Header.Set("X-Akasha-Reservoir", c.namespace.ReservoirID)
	}
	if c.namespace.AgentID != "" {
		req.Header.Set("X-Akasha-Agent", c.namespace.AgentID)
	}
	if c.namespace.DataspaceID != "" {
		req.Header.Set("X-Akasha-Dataspace", c.namespace.DataspaceID)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("do request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode >= 400 {
		var apiErr Error
		apiErr.Code = resp.StatusCode
		if err := json.Unmarshal(respBody, &apiErr); err != nil {
			apiErr.Message = string(respBody)
		}
		return nil, &apiErr
	}

	return respBody, nil
}

// ===========================================
// Core Runtime Client
// ===========================================

// CoreRuntimeClient provides core storage operations.
type CoreRuntimeClient struct {
	runtime *RuntimeClient
}

// KeyspaceInfo represents keyspace metadata.
type KeyspaceInfo struct {
	Name      string         `json:"name"`
	Model     string         `json:"model"`
	Config    map[string]any `json:"config,omitempty"`
	CreatedAt string         `json:"created_at,omitempty"`
	ItemCount int64          `json:"item_count,omitempty"`
}

// Stats returns engine statistics.
func (c *CoreRuntimeClient) Stats(ctx context.Context) (map[string]any, error) {
	resp, err := c.runtime.doRequest(ctx, "GET", "/v1/stats", nil)
	if err != nil {
		return nil, err
	}
	var result map[string]any
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ListKeyspaces returns all keyspaces.
func (c *CoreRuntimeClient) ListKeyspaces(ctx context.Context) ([]KeyspaceInfo, error) {
	resp, err := c.runtime.doRequest(ctx, "GET", "/v1/keyspaces", nil)
	if err != nil {
		return nil, err
	}
	var result struct {
		Keyspaces []KeyspaceInfo `json:"keyspaces"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return result.Keyspaces, nil
}

// CreateKeyspace creates a new keyspace.
func (c *CoreRuntimeClient) CreateKeyspace(ctx context.Context, name, model string, config map[string]any) (*KeyspaceInfo, error) {
	req := map[string]any{"name": name, "model": model}
	if config != nil {
		req["config"] = config
	}
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/keyspaces", req)
	if err != nil {
		return nil, err
	}
	var result KeyspaceInfo
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetKeyspace returns keyspace info.
func (c *CoreRuntimeClient) GetKeyspace(ctx context.Context, name string) (*KeyspaceInfo, error) {
	resp, err := c.runtime.doRequest(ctx, "GET", "/v1/keyspaces/"+url.PathEscape(name), nil)
	if err != nil {
		return nil, err
	}
	var result KeyspaceInfo
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// DeleteKeyspace deletes a keyspace.
func (c *CoreRuntimeClient) DeleteKeyspace(ctx context.Context, name string) error {
	_, err := c.runtime.doRequest(ctx, "DELETE", "/v1/keyspaces/"+url.PathEscape(name), nil)
	return err
}

// Store stores an item in a keyspace.
func (c *CoreRuntimeClient) Store(ctx context.Context, keyspace string, item map[string]any) (string, error) {
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/"+url.PathEscape(keyspace), item)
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

// Get retrieves an item by ID.
func (c *CoreRuntimeClient) Get(ctx context.Context, keyspace, itemID string) (map[string]any, error) {
	resp, err := c.runtime.doRequest(ctx, "GET", "/v1/"+url.PathEscape(keyspace)+"/"+url.PathEscape(itemID), nil)
	if err != nil {
		return nil, err
	}
	var result map[string]any
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// Delete deletes an item.
func (c *CoreRuntimeClient) Delete(ctx context.Context, keyspace, itemID string) error {
	_, err := c.runtime.doRequest(ctx, "DELETE", "/v1/"+url.PathEscape(keyspace)+"/"+url.PathEscape(itemID), nil)
	return err
}

// Query queries items in a keyspace.
func (c *CoreRuntimeClient) Query(ctx context.Context, keyspace string, query map[string]any, limit, offset int) ([]map[string]any, error) {
	req := map[string]any{"query": query, "limit": limit, "offset": offset}
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/"+url.PathEscape(keyspace)+"/query", req)
	if err != nil {
		return nil, err
	}
	var result struct {
		Items []map[string]any `json:"items"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return result.Items, nil
}

// TextSearch performs full-text search across keyspaces.
func (c *CoreRuntimeClient) TextSearch(ctx context.Context, query string, keyspaces []string, limit int) ([]map[string]any, error) {
	req := map[string]any{"query": query, "limit": limit}
	if keyspaces != nil {
		req["keyspaces"] = keyspaces
	}
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/search/text", req)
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

// TransactionInfo represents a transaction.
type TransactionInfo struct {
	TxID      string `json:"tx_id"`
	Status    string `json:"status"`
	StartedAt string `json:"started_at"`
}

// BeginTransaction starts a new transaction.
func (c *CoreRuntimeClient) BeginTransaction(ctx context.Context) (*TransactionInfo, error) {
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/tx/begin", map[string]any{})
	if err != nil {
		return nil, err
	}
	var result TransactionInfo
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// CommitTransaction commits a transaction.
func (c *CoreRuntimeClient) CommitTransaction(ctx context.Context, txID string) error {
	_, err := c.runtime.doRequest(ctx, "POST", "/v1/tx/commit", map[string]any{"tx_id": txID})
	return err
}

// AbortTransaction aborts a transaction.
func (c *CoreRuntimeClient) AbortTransaction(ctx context.Context, txID string) error {
	_, err := c.runtime.doRequest(ctx, "POST", "/v1/tx/abort", map[string]any{"tx_id": txID})
	return err
}

// Analyze analyzes storage for optimization hints.
func (c *CoreRuntimeClient) Analyze(ctx context.Context, keyspace string) (map[string]any, error) {
	req := map[string]any{}
	if keyspace != "" {
		req["keyspace"] = keyspace
	}
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/analyze", req)
	if err != nil {
		return nil, err
	}
	var result map[string]any
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// Compact compacts storage to reclaim space.
func (c *CoreRuntimeClient) Compact(ctx context.Context, keyspace string) (map[string]any, error) {
	req := map[string]any{}
	if keyspace != "" {
		req["keyspace"] = keyspace
	}
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/compact", req)
	if err != nil {
		return nil, err
	}
	var result map[string]any
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// Reindex rebuilds indexes.
func (c *CoreRuntimeClient) Reindex(ctx context.Context, keyspace string) (map[string]any, error) {
	req := map[string]any{}
	if keyspace != "" {
		req["keyspace"] = keyspace
	}
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/reindex", req)
	if err != nil {
		return nil, err
	}
	var result map[string]any
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ClearCache clears all caches.
func (c *CoreRuntimeClient) ClearCache(ctx context.Context) error {
	_, err := c.runtime.doRequest(ctx, "POST", "/v1/clear_cache", map[string]any{})
	return err
}
