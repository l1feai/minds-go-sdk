package akasha

import (
	"context"
	"encoding/json"
	"net/url"
)

// MHNRuntimeClient provides Modern Hopfield Network operations.
type MHNRuntimeClient struct {
	runtime *RuntimeClient
}

// MHNNetworkInfo represents a Modern Hopfield Network.
type MHNNetworkInfo struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	PatternDim  int            `json:"pattern_dim"`
	PatternCount int           `json:"pattern_count"`
	Beta        float64        `json:"beta"`
	Config      map[string]any `json:"config,omitempty"`
	CreatedAt   string         `json:"created_at,omitempty"`
}

// RetrievalResult represents a retrieval result.
type RetrievalResult struct {
	Pattern    []float32      `json:"pattern"`
	Similarity float64        `json:"similarity"`
	PatternID  string         `json:"pattern_id,omitempty"`
	Metadata   map[string]any `json:"metadata,omitempty"`
}

// CreateNetwork creates a new MHN.
func (c *MHNRuntimeClient) CreateNetwork(ctx context.Context, name string, patternDim int, beta float64, config map[string]any) (*MHNNetworkInfo, error) {
	req := map[string]any{
		"name":        name,
		"pattern_dim": patternDim,
		"beta":        beta,
	}
	if config != nil {
		req["config"] = config
	}
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/mhn/networks", req)
	if err != nil {
		return nil, err
	}
	var result MHNNetworkInfo
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetNetwork retrieves network info.
func (c *MHNRuntimeClient) GetNetwork(ctx context.Context, networkID string) (*MHNNetworkInfo, error) {
	resp, err := c.runtime.doRequest(ctx, "GET", "/v1/mhn/networks/"+url.PathEscape(networkID), nil)
	if err != nil {
		return nil, err
	}
	var result MHNNetworkInfo
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ListNetworks lists all MHN networks.
func (c *MHNRuntimeClient) ListNetworks(ctx context.Context) ([]MHNNetworkInfo, error) {
	resp, err := c.runtime.doRequest(ctx, "GET", "/v1/mhn/networks", nil)
	if err != nil {
		return nil, err
	}
	var result struct {
		Networks []MHNNetworkInfo `json:"networks"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return result.Networks, nil
}

// DeleteNetwork deletes a network.
func (c *MHNRuntimeClient) DeleteNetwork(ctx context.Context, networkID string) error {
	_, err := c.runtime.doRequest(ctx, "DELETE", "/v1/mhn/networks/"+url.PathEscape(networkID), nil)
	return err
}

// StorePatterns stores patterns in the network.
func (c *MHNRuntimeClient) StorePatterns(ctx context.Context, networkID string, patterns [][]float32, ids []string, metadata []map[string]any) (int, error) {
	req := map[string]any{
		"patterns": patterns,
	}
	if ids != nil {
		req["ids"] = ids
	}
	if metadata != nil {
		req["metadata"] = metadata
	}
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/mhn/networks/"+url.PathEscape(networkID)+"/store", req)
	if err != nil {
		return 0, err
	}
	var result struct {
		Stored int `json:"stored"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return 0, err
	}
	return result.Stored, nil
}

// Retrieve retrieves the nearest pattern.
func (c *MHNRuntimeClient) Retrieve(ctx context.Context, networkID string, query []float32) (*RetrievalResult, error) {
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/mhn/networks/"+url.PathEscape(networkID)+"/retrieve", map[string]any{
		"query": query,
	})
	if err != nil {
		return nil, err
	}
	var result RetrievalResult
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// RetrieveK retrieves top-K nearest patterns.
func (c *MHNRuntimeClient) RetrieveK(ctx context.Context, networkID string, query []float32, k int) ([]RetrievalResult, error) {
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/mhn/networks/"+url.PathEscape(networkID)+"/retrieve_k", map[string]any{
		"query": query,
		"k":     k,
	})
	if err != nil {
		return nil, err
	}
	var result struct {
		Results []RetrievalResult `json:"results"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return result.Results, nil
}

// Associate performs associative retrieval.
func (c *MHNRuntimeClient) Associate(ctx context.Context, networkID string, partial []float32, iterations int) (*RetrievalResult, error) {
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/mhn/networks/"+url.PathEscape(networkID)+"/associate", map[string]any{
		"partial":    partial,
		"iterations": iterations,
	})
	if err != nil {
		return nil, err
	}
	var result RetrievalResult
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Update updates stored patterns.
func (c *MHNRuntimeClient) Update(ctx context.Context, networkID string, patterns [][]float32, learningRate float64) error {
	_, err := c.runtime.doRequest(ctx, "POST", "/v1/mhn/networks/"+url.PathEscape(networkID)+"/update", map[string]any{
		"patterns":      patterns,
		"learning_rate": learningRate,
	})
	return err
}

// Clear clears all patterns from a network.
func (c *MHNRuntimeClient) Clear(ctx context.Context, networkID string) error {
	_, err := c.runtime.doRequest(ctx, "POST", "/v1/mhn/networks/"+url.PathEscape(networkID)+"/clear", map[string]any{})
	return err
}

// GetEnergy computes the energy of a pattern.
func (c *MHNRuntimeClient) GetEnergy(ctx context.Context, networkID string, pattern []float32) (float64, error) {
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/mhn/networks/"+url.PathEscape(networkID)+"/energy", map[string]any{
		"pattern": pattern,
	})
	if err != nil {
		return 0, err
	}
	var result struct {
		Energy float64 `json:"energy"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return 0, err
	}
	return result.Energy, nil
}

// GetStats returns MHN runtime statistics.
func (c *MHNRuntimeClient) GetStats(ctx context.Context) (map[string]any, error) {
	resp, err := c.runtime.doRequest(ctx, "GET", "/v1/mhn/stats", nil)
	if err != nil {
		return nil, err
	}
	var result map[string]any
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return result, nil
}
