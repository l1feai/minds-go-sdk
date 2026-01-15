package akasha

import (
	"context"
	"encoding/json"
	"net/url"
)

// MLRuntimeClient provides machine learning operations.
type MLRuntimeClient struct {
	runtime *RuntimeClient
}

// ModelInfo represents a registered model.
type ModelInfo struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Version     string         `json:"version"`
	Framework   string         `json:"framework"`
	InputShape  []int          `json:"input_shape,omitempty"`
	OutputShape []int          `json:"output_shape,omitempty"`
	Metadata    map[string]any `json:"metadata,omitempty"`
	CreatedAt   string         `json:"created_at,omitempty"`
}

// InferenceResult represents an inference result.
type InferenceResult struct {
	Output     any            `json:"output"`
	Latency    float64        `json:"latency_ms"`
	ModelID    string         `json:"model_id"`
	Metadata   map[string]any `json:"metadata,omitempty"`
}

// RegisterModel registers a new model.
func (c *MLRuntimeClient) RegisterModel(ctx context.Context, name, version, framework string, modelData []byte, metadata map[string]any) (*ModelInfo, error) {
	req := map[string]any{
		"name":       name,
		"version":    version,
		"framework":  framework,
		"model_data": modelData,
	}
	if metadata != nil {
		req["metadata"] = metadata
	}
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/ml/models", req)
	if err != nil {
		return nil, err
	}
	var result ModelInfo
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetModel retrieves model info.
func (c *MLRuntimeClient) GetModel(ctx context.Context, modelID string) (*ModelInfo, error) {
	resp, err := c.runtime.doRequest(ctx, "GET", "/v1/ml/models/"+url.PathEscape(modelID), nil)
	if err != nil {
		return nil, err
	}
	var result ModelInfo
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ListModels lists all registered models.
func (c *MLRuntimeClient) ListModels(ctx context.Context) ([]ModelInfo, error) {
	resp, err := c.runtime.doRequest(ctx, "GET", "/v1/ml/models", nil)
	if err != nil {
		return nil, err
	}
	var result struct {
		Models []ModelInfo `json:"models"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return result.Models, nil
}

// DeleteModel deletes a model.
func (c *MLRuntimeClient) DeleteModel(ctx context.Context, modelID string) error {
	_, err := c.runtime.doRequest(ctx, "DELETE", "/v1/ml/models/"+url.PathEscape(modelID), nil)
	return err
}

// Infer performs inference.
func (c *MLRuntimeClient) Infer(ctx context.Context, modelID string, input any) (*InferenceResult, error) {
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/ml/infer", map[string]any{
		"model_id": modelID,
		"input":    input,
	})
	if err != nil {
		return nil, err
	}
	var result InferenceResult
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// BatchInfer performs batch inference.
func (c *MLRuntimeClient) BatchInfer(ctx context.Context, modelID string, inputs []any) ([]InferenceResult, error) {
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/ml/infer/batch", map[string]any{
		"model_id": modelID,
		"inputs":   inputs,
	})
	if err != nil {
		return nil, err
	}
	var result struct {
		Results []InferenceResult `json:"results"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return result.Results, nil
}

// Embed generates embeddings.
func (c *MLRuntimeClient) Embed(ctx context.Context, modelID string, texts []string) ([][]float32, error) {
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/ml/embed", map[string]any{
		"model_id": modelID,
		"texts":    texts,
	})
	if err != nil {
		return nil, err
	}
	var result struct {
		Embeddings [][]float32 `json:"embeddings"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return result.Embeddings, nil
}

// Classify performs classification.
func (c *MLRuntimeClient) Classify(ctx context.Context, modelID string, input any) (map[string]float64, error) {
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/ml/classify", map[string]any{
		"model_id": modelID,
		"input":    input,
	})
	if err != nil {
		return nil, err
	}
	var result struct {
		Scores map[string]float64 `json:"scores"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return result.Scores, nil
}

// GetStats returns ML runtime statistics.
func (c *MLRuntimeClient) GetStats(ctx context.Context) (map[string]any, error) {
	resp, err := c.runtime.doRequest(ctx, "GET", "/v1/ml/stats", nil)
	if err != nil {
		return nil, err
	}
	var result map[string]any
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// WarmUp warms up a model.
func (c *MLRuntimeClient) WarmUp(ctx context.Context, modelID string) error {
	_, err := c.runtime.doRequest(ctx, "POST", "/v1/ml/models/"+url.PathEscape(modelID)+"/warmup", map[string]any{})
	return err
}
