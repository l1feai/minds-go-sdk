package akasha

import (
	"context"
	"encoding/json"
	"net/url"
)

// VectorRuntimeClient provides vector index operations.
type VectorRuntimeClient struct {
	runtime *RuntimeClient
}

// VectorIndexInfo represents a vector index.
type VectorIndexInfo struct {
	Name      string         `json:"name"`
	Dimension int            `json:"dimension"`
	Metric    string         `json:"metric"` // cosine, euclidean, dot
	Count     int64          `json:"count"`
	Config    map[string]any `json:"config,omitempty"`
}

// VectorSearchResult represents a search result.
type VectorSearchResult struct {
	ID       string         `json:"id"`
	Score    float64        `json:"score"`
	Metadata map[string]any `json:"metadata,omitempty"`
	Vector   []float32      `json:"vector,omitempty"`
}

// CreateIndex creates a vector index.
func (c *VectorRuntimeClient) CreateIndex(ctx context.Context, name string, dimension int, metric string, config map[string]any) (*VectorIndexInfo, error) {
	req := map[string]any{
		"name":      name,
		"dimension": dimension,
		"metric":    metric,
	}
	if config != nil {
		req["config"] = config
	}
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/vector/create", req)
	if err != nil {
		return nil, err
	}
	var result VectorIndexInfo
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ListIndices returns all vector indices.
func (c *VectorRuntimeClient) ListIndices(ctx context.Context) ([]VectorIndexInfo, error) {
	resp, err := c.runtime.doRequest(ctx, "GET", "/v1/vector", nil)
	if err != nil {
		return nil, err
	}
	var result struct {
		Indices []VectorIndexInfo `json:"indices"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return result.Indices, nil
}

// DeleteIndex deletes a vector index.
func (c *VectorRuntimeClient) DeleteIndex(ctx context.Context, name string) error {
	_, err := c.runtime.doRequest(ctx, "DELETE", "/v1/vector/"+url.PathEscape(name), nil)
	return err
}

// Add adds vectors to an index.
func (c *VectorRuntimeClient) Add(ctx context.Context, indexName string, vectors [][]float32, ids []string, metadata []map[string]any) (int, error) {
	req := map[string]any{
		"index_name": indexName,
		"vectors":    vectors,
		"ids":        ids,
	}
	if metadata != nil {
		req["metadata"] = metadata
	}
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/vector/add", req)
	if err != nil {
		return 0, err
	}
	var result struct {
		Added int `json:"added"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return 0, err
	}
	return result.Added, nil
}

// Search searches for similar vectors.
func (c *VectorRuntimeClient) Search(ctx context.Context, indexName string, query []float32, topK int, filter map[string]any) ([]VectorSearchResult, error) {
	req := map[string]any{
		"index_name": indexName,
		"query":      query,
		"top_k":      topK,
	}
	if filter != nil {
		req["filter"] = filter
	}
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/vector/search", req)
	if err != nil {
		return nil, err
	}
	var result struct {
		Results []VectorSearchResult `json:"results"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return result.Results, nil
}

// DeleteVectors deletes vectors by IDs.
func (c *VectorRuntimeClient) DeleteVectors(ctx context.Context, indexName string, ids []string) (int, error) {
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/vector/delete", map[string]any{
		"index_name": indexName,
		"ids":        ids,
	})
	if err != nil {
		return 0, err
	}
	var result struct {
		Deleted int `json:"deleted"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return 0, err
	}
	return result.Deleted, nil
}

// GetStats returns index statistics.
func (c *VectorRuntimeClient) GetStats(ctx context.Context, indexName string) (map[string]any, error) {
	resp, err := c.runtime.doRequest(ctx, "GET", "/v1/vector/"+url.PathEscape(indexName)+"/stats", nil)
	if err != nil {
		return nil, err
	}
	var result map[string]any
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// Save saves an index to disk.
func (c *VectorRuntimeClient) Save(ctx context.Context, indexName, path string) error {
	_, err := c.runtime.doRequest(ctx, "POST", "/v1/vector/save", map[string]any{
		"index_name": indexName,
		"path":       path,
	})
	return err
}

// Load loads an index from disk.
func (c *VectorRuntimeClient) Load(ctx context.Context, indexName, path string) error {
	_, err := c.runtime.doRequest(ctx, "POST", "/v1/vector/load", map[string]any{
		"index_name": indexName,
		"path":       path,
	})
	return err
}
