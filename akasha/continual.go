package akasha

import (
	"context"
	"encoding/json"
	"net/url"
)

// ContinualRuntimeClient provides continual learning operations.
type ContinualRuntimeClient struct {
	runtime *RuntimeClient
}

// TaskInfo represents a learning task.
type TaskInfo struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Status      string         `json:"status"`
	DatasetSize int            `json:"dataset_size"`
	Progress    float64        `json:"progress"`
	Metrics     map[string]any `json:"metrics,omitempty"`
	CreatedAt   string         `json:"created_at,omitempty"`
}

// LearningProgress represents learning progress.
type LearningProgress struct {
	TaskID     string         `json:"task_id"`
	Epoch      int            `json:"epoch"`
	TotalEpoch int            `json:"total_epochs"`
	Loss       float64        `json:"loss"`
	Metrics    map[string]any `json:"metrics,omitempty"`
}

// CreateTask creates a new learning task.
func (c *ContinualRuntimeClient) CreateTask(ctx context.Context, name string, config map[string]any) (*TaskInfo, error) {
	req := map[string]any{"name": name}
	if config != nil {
		req["config"] = config
	}
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/continual/tasks", req)
	if err != nil {
		return nil, err
	}
	var result TaskInfo
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetTask retrieves task info.
func (c *ContinualRuntimeClient) GetTask(ctx context.Context, taskID string) (*TaskInfo, error) {
	resp, err := c.runtime.doRequest(ctx, "GET", "/v1/continual/tasks/"+url.PathEscape(taskID), nil)
	if err != nil {
		return nil, err
	}
	var result TaskInfo
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ListTasks lists all learning tasks.
func (c *ContinualRuntimeClient) ListTasks(ctx context.Context) ([]TaskInfo, error) {
	resp, err := c.runtime.doRequest(ctx, "GET", "/v1/continual/tasks", nil)
	if err != nil {
		return nil, err
	}
	var result struct {
		Tasks []TaskInfo `json:"tasks"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return result.Tasks, nil
}

// DeleteTask deletes a task.
func (c *ContinualRuntimeClient) DeleteTask(ctx context.Context, taskID string) error {
	_, err := c.runtime.doRequest(ctx, "DELETE", "/v1/continual/tasks/"+url.PathEscape(taskID), nil)
	return err
}

// AddSamples adds training samples.
func (c *ContinualRuntimeClient) AddSamples(ctx context.Context, taskID string, samples []map[string]any) (int, error) {
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/continual/tasks/"+url.PathEscape(taskID)+"/samples", map[string]any{
		"samples": samples,
	})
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

// Train starts training.
func (c *ContinualRuntimeClient) Train(ctx context.Context, taskID string, epochs int, config map[string]any) (*LearningProgress, error) {
	req := map[string]any{
		"epochs": epochs,
	}
	if config != nil {
		req["config"] = config
	}
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/continual/tasks/"+url.PathEscape(taskID)+"/train", req)
	if err != nil {
		return nil, err
	}
	var result LearningProgress
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetProgress retrieves training progress.
func (c *ContinualRuntimeClient) GetProgress(ctx context.Context, taskID string) (*LearningProgress, error) {
	resp, err := c.runtime.doRequest(ctx, "GET", "/v1/continual/tasks/"+url.PathEscape(taskID)+"/progress", nil)
	if err != nil {
		return nil, err
	}
	var result LearningProgress
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Consolidate consolidates learned knowledge.
func (c *ContinualRuntimeClient) Consolidate(ctx context.Context, taskID string) (map[string]any, error) {
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/continual/tasks/"+url.PathEscape(taskID)+"/consolidate", map[string]any{})
	if err != nil {
		return nil, err
	}
	var result map[string]any
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// Replay performs experience replay.
func (c *ContinualRuntimeClient) Replay(ctx context.Context, taskID string, numSamples int) (map[string]any, error) {
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/continual/tasks/"+url.PathEscape(taskID)+"/replay", map[string]any{
		"num_samples": numSamples,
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

// Evaluate evaluates task performance.
func (c *ContinualRuntimeClient) Evaluate(ctx context.Context, taskID string, testData []map[string]any) (map[string]any, error) {
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/continual/tasks/"+url.PathEscape(taskID)+"/evaluate", map[string]any{
		"test_data": testData,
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

// GetStats returns continual learning statistics.
func (c *ContinualRuntimeClient) GetStats(ctx context.Context) (map[string]any, error) {
	resp, err := c.runtime.doRequest(ctx, "GET", "/v1/continual/stats", nil)
	if err != nil {
		return nil, err
	}
	var result map[string]any
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// ExportModel exports a trained model.
func (c *ContinualRuntimeClient) ExportModel(ctx context.Context, taskID string, format string) ([]byte, error) {
	return c.runtime.doRequest(ctx, "POST", "/v1/continual/tasks/"+url.PathEscape(taskID)+"/export", map[string]any{
		"format": format,
	})
}
