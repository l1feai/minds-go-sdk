package akasha

import (
	"context"
	"encoding/json"
)

// GraphRuntimeClient provides graph database operations.
type GraphRuntimeClient struct {
	runtime *RuntimeClient
}

// CypherResult represents a cypher query result.
type CypherResult struct {
	Rows []map[string]any `json:"rows"`
}

// Cypher executes a Cypher query.
func (c *GraphRuntimeClient) Cypher(ctx context.Context, query string) ([]map[string]any, error) {
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/graph/cypher", map[string]any{"query": query})
	if err != nil {
		return nil, err
	}
	var result []map[string]any
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// SearchResult represents a text search result.
type SearchResult struct {
	EntityID string  `json:"entity_id"`
	Score    float64 `json:"score"`
}

// TextSearch performs full-text search on the graph.
func (c *GraphRuntimeClient) TextSearch(ctx context.Context, query string, limit int) ([]SearchResult, error) {
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/graph/fulltext/search", map[string]any{
		"query": query,
		"limit": limit,
	})
	if err != nil {
		return nil, err
	}
	var result []SearchResult
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// EnsurePropertyIndex creates a property index.
func (c *GraphRuntimeClient) EnsurePropertyIndex(ctx context.Context, property string) error {
	_, err := c.runtime.doRequest(ctx, "POST", "/v1/graph/index/ensure/property", map[string]any{
		"property": property,
	})
	return err
}

// IndexStats returns index statistics.
func (c *GraphRuntimeClient) IndexStats(ctx context.Context) (map[string]any, error) {
	resp, err := c.runtime.doRequest(ctx, "GET", "/v1/graph/index/stats", nil)
	if err != nil {
		return nil, err
	}
	var result map[string]any
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// PageRank computes PageRank scores.
func (c *GraphRuntimeClient) PageRank(ctx context.Context, dampingFactor float64) (map[string]any, error) {
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/graph/alg/pagerank", map[string]any{
		"damping_factor": dampingFactor,
	})
	if err != nil {
		return nil, err
	}
	var result map[string]any
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ShortestPath finds the shortest path between two nodes.
func (c *GraphRuntimeClient) ShortestPath(ctx context.Context, source, target string) (map[string]any, error) {
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/graph/alg/shortest_path", map[string]any{
		"source": source,
		"target": target,
	})
	if err != nil {
		return nil, err
	}
	var result map[string]any
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ConnectedComponents finds connected components.
func (c *GraphRuntimeClient) ConnectedComponents(ctx context.Context, strong bool) (map[string]any, error) {
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/graph/alg/components", map[string]any{
		"strong": strong,
	})
	if err != nil {
		return nil, err
	}
	var result map[string]any
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// MicrotheorySwitch switches to a different microtheory.
func (c *GraphRuntimeClient) MicrotheorySwitch(ctx context.Context, name string) error {
	_, err := c.runtime.doRequest(ctx, "POST", "/v1/graph/microtheory/switch", map[string]any{
		"name": name,
	})
	return err
}

// MicrotheoryKeyspace returns the keyspace for a microtheory.
func (c *GraphRuntimeClient) MicrotheoryKeyspace(ctx context.Context, name string) (string, error) {
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/graph/microtheory/keyspace", map[string]any{
		"name": name,
	})
	if err != nil {
		return "", err
	}
	var result struct {
		Keyspace string `json:"keyspace"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return "", err
	}
	return result.Keyspace, nil
}

// SchemaMetadata returns graph schema metadata.
func (c *GraphRuntimeClient) SchemaMetadata(ctx context.Context) (map[string]any, error) {
	resp, err := c.runtime.doRequest(ctx, "GET", "/v1/graph/schema", nil)
	if err != nil {
		return nil, err
	}
	var result map[string]any
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return result, nil
}
