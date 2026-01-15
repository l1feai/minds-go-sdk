package akasha

import (
	"context"
	"encoding/json"
	"net/url"
)

// SNNRuntimeClient provides spiking neural network operations.
type SNNRuntimeClient struct {
	runtime *RuntimeClient
}

// SNNNetworkInfo represents a spiking neural network.
type SNNNetworkInfo struct {
	ID           string         `json:"id"`
	Name         string         `json:"name"`
	Architecture string         `json:"architecture"`
	NeuronCount  int            `json:"neuron_count"`
	SynapseCount int            `json:"synapse_count"`
	Config       map[string]any `json:"config,omitempty"`
	CreatedAt    string         `json:"created_at,omitempty"`
}

// SpikeTrainResult represents a spike train output.
type SpikeTrainResult struct {
	NetworkID  string      `json:"network_id"`
	SpikeTrain [][]float64 `json:"spike_train"`
	Timestamps []float64   `json:"timestamps"`
	Duration   float64     `json:"duration_ms"`
}

// CreateNetwork creates a new SNN.
func (c *SNNRuntimeClient) CreateNetwork(ctx context.Context, name, architecture string, config map[string]any) (*SNNNetworkInfo, error) {
	req := map[string]any{
		"name":         name,
		"architecture": architecture,
	}
	if config != nil {
		req["config"] = config
	}
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/snn/networks", req)
	if err != nil {
		return nil, err
	}
	var result SNNNetworkInfo
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetNetwork retrieves network info.
func (c *SNNRuntimeClient) GetNetwork(ctx context.Context, networkID string) (*SNNNetworkInfo, error) {
	resp, err := c.runtime.doRequest(ctx, "GET", "/v1/snn/networks/"+url.PathEscape(networkID), nil)
	if err != nil {
		return nil, err
	}
	var result SNNNetworkInfo
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ListNetworks lists all SNN networks.
func (c *SNNRuntimeClient) ListNetworks(ctx context.Context) ([]SNNNetworkInfo, error) {
	resp, err := c.runtime.doRequest(ctx, "GET", "/v1/snn/networks", nil)
	if err != nil {
		return nil, err
	}
	var result struct {
		Networks []SNNNetworkInfo `json:"networks"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return result.Networks, nil
}

// DeleteNetwork deletes a network.
func (c *SNNRuntimeClient) DeleteNetwork(ctx context.Context, networkID string) error {
	_, err := c.runtime.doRequest(ctx, "DELETE", "/v1/snn/networks/"+url.PathEscape(networkID), nil)
	return err
}

// Simulate runs a simulation.
func (c *SNNRuntimeClient) Simulate(ctx context.Context, networkID string, input [][]float64, durationMs float64) (*SpikeTrainResult, error) {
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/snn/simulate", map[string]any{
		"network_id":  networkID,
		"input":       input,
		"duration_ms": durationMs,
	})
	if err != nil {
		return nil, err
	}
	var result SpikeTrainResult
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// Train trains a network with STDP.
func (c *SNNRuntimeClient) Train(ctx context.Context, networkID string, trainingData [][][]float64, epochs int, config map[string]any) (map[string]any, error) {
	req := map[string]any{
		"network_id":    networkID,
		"training_data": trainingData,
		"epochs":        epochs,
	}
	if config != nil {
		req["config"] = config
	}
	resp, err := c.runtime.doRequest(ctx, "POST", "/v1/snn/train", req)
	if err != nil {
		return nil, err
	}
	var result map[string]any
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetWeights retrieves network weights.
func (c *SNNRuntimeClient) GetWeights(ctx context.Context, networkID string) (map[string]any, error) {
	resp, err := c.runtime.doRequest(ctx, "GET", "/v1/snn/networks/"+url.PathEscape(networkID)+"/weights", nil)
	if err != nil {
		return nil, err
	}
	var result map[string]any
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// SetWeights sets network weights.
func (c *SNNRuntimeClient) SetWeights(ctx context.Context, networkID string, weights map[string]any) error {
	_, err := c.runtime.doRequest(ctx, "POST", "/v1/snn/networks/"+url.PathEscape(networkID)+"/weights", weights)
	return err
}

// Reset resets network state.
func (c *SNNRuntimeClient) Reset(ctx context.Context, networkID string) error {
	_, err := c.runtime.doRequest(ctx, "POST", "/v1/snn/networks/"+url.PathEscape(networkID)+"/reset", map[string]any{})
	return err
}

// GetStats returns SNN runtime statistics.
func (c *SNNRuntimeClient) GetStats(ctx context.Context) (map[string]any, error) {
	resp, err := c.runtime.doRequest(ctx, "GET", "/v1/snn/stats", nil)
	if err != nil {
		return nil, err
	}
	var result map[string]any
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, err
	}
	return result, nil
}
