package akasha

import (
	"context"
	"encoding/json"
)

// AnalyticsRuntimeClient provides SQL analytics operations.
type AnalyticsRuntimeClient struct {
	runtime *RuntimeClient
}

// SQL executes a SQL query.
func (c *AnalyticsRuntimeClient) SQL(ctx context.Context, query string) ([]map[string]any, error) {
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/analytics/sql", map[string]any{
		"query": query,
	})
	if err != nil {
		return nil, err
	}
	var result []map[string]any
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// RegisterCSV registers a CSV data source.
func (c *AnalyticsRuntimeClient) RegisterCSV(ctx context.Context, name, path string) error {
	_, err := c.runtime.doRequest(ctx, "POST", "/v1/analytics/sources/csv", map[string]any{
		"name": name,
		"path": path,
	})
	return err
}

// RegisterParquet registers a Parquet data source.
func (c *AnalyticsRuntimeClient) RegisterParquet(ctx context.Context, name, path string) error {
	_, err := c.runtime.doRequest(ctx, "POST", "/v1/analytics/sources/parquet", map[string]any{
		"name": name,
		"path": path,
	})
	return err
}

// RegisterCore registers a core keyspace as a data source.
func (c *AnalyticsRuntimeClient) RegisterCore(ctx context.Context, name, keyspace string) error {
	_, err := c.runtime.doRequest(ctx, "POST", "/v1/analytics/sources/core", map[string]any{
		"name":     name,
		"keyspace": keyspace,
	})
	return err
}

// SetOptions sets analytics engine options.
func (c *AnalyticsRuntimeClient) SetOptions(ctx context.Context, options map[string]any) error {
	_, err := c.runtime.doRequest(ctx, "POST", "/v1/analytics/options", options)
	return err
}

// CacheClear clears the query cache.
func (c *AnalyticsRuntimeClient) CacheClear(ctx context.Context) error {
	_, err := c.runtime.doRequest(ctx, "POST", "/v1/analytics/cache/clear", map[string]any{})
	return err
}

// CacheStats returns cache statistics.
func (c *AnalyticsRuntimeClient) CacheStats(ctx context.Context) (map[string]any, error) {
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/analytics/cache/get_stats", map[string]any{})
	if err != nil {
		return nil, err
	}
	var result map[string]any
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return result, nil
}
