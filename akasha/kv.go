package akasha

import (
	"context"
	"encoding/json"
	"net/url"
)

// KVClient provides key-value store operations.
type KVClient struct {
	runtime *RuntimeClient
}

// KVItem represents a key-value item.
type KVItem struct {
	Key      string         `json:"key"`
	Value    any            `json:"value"`
	Version  int64          `json:"version,omitempty"`
	Metadata map[string]any `json:"metadata,omitempty"`
}

// KVScanResult represents a scan result.
type KVScanResult struct {
	Items   []KVItem `json:"items"`
	Cursor  string   `json:"cursor,omitempty"`
	HasMore bool     `json:"has_more"`
}

// Get retrieves a value by key.
func (c *KVClient) Get(ctx context.Context, key string) (*KVItem, error) {
	resp, err := c.runtime.doRequest(ctx, "GET", "/v1/kv/"+url.PathEscape(key), nil)
	if err != nil {
		return nil, err
	}
	var result KVItem
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Set stores a key-value pair.
func (c *KVClient) Set(ctx context.Context, key string, value any, metadata map[string]any) (int64, error) {
	req := map[string]any{"key": key, "value": value}
	if metadata != nil {
		req["metadata"] = metadata
	}
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/kv", req)
	if err != nil {
		return 0, err
	}
	var result struct {
		Version int64 `json:"version"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return 0, err
	}
	return result.Version, nil
}

// Delete removes a key.
func (c *KVClient) Delete(ctx context.Context, key string) error {
	_, err := c.runtime.doRequest(ctx, "DELETE", "/v1/kv/"+url.PathEscape(key), nil)
	return err
}

// Exists checks if a key exists.
func (c *KVClient) Exists(ctx context.Context, key string) (bool, error) {
	resp, err := c.runtime.doRequest(ctx, "GET", "/v1/kv/"+url.PathEscape(key)+"/exists", nil)
	if err != nil {
		return false, err
	}
	var result struct {
		Exists bool `json:"exists"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return false, err
	}
	return result.Exists, nil
}

// Scan scans keys with optional prefix.
func (c *KVClient) Scan(ctx context.Context, prefix string, cursor string, limit int) (*KVScanResult, error) {
	req := map[string]any{"limit": limit}
	if prefix != "" {
		req["prefix"] = prefix
	}
	if cursor != "" {
		req["cursor"] = cursor
	}
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/kv/scan", req)
	if err != nil {
		return nil, err
	}
	var result KVScanResult
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// MGet retrieves multiple values.
func (c *KVClient) MGet(ctx context.Context, keys []string) ([]KVItem, error) {
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/kv/mget", map[string]any{"keys": keys})
	if err != nil {
		return nil, err
	}
	var result struct {
		Items []KVItem `json:"items"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return result.Items, nil
}

// MSet stores multiple key-value pairs.
func (c *KVClient) MSet(ctx context.Context, items []KVItem) error {
	_, err := c.runtime.doRequest(ctx, "POST", "/v1/kv/mset", map[string]any{"items": items})
	return err
}

// Incr increments a numeric value.
func (c *KVClient) Incr(ctx context.Context, key string, delta int64) (int64, error) {
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/kv/incr", map[string]any{"key": key, "delta": delta})
	if err != nil {
		return 0, err
	}
	var result struct {
		Value int64 `json:"value"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return 0, err
	}
	return result.Value, nil
}

// SetEx sets with expiration.
func (c *KVClient) SetEx(ctx context.Context, key string, value any, ttlSecs int) error {
	_, err := c.runtime.doRequest(ctx, "POST", "/v1/kv/setex", map[string]any{
		"key":      key,
		"value":    value,
		"ttl_secs": ttlSecs,
	})
	return err
}
