// Package akasha provides a Go SDK for the Akasha cognitive database.
//
// The SDK is organized into two main areas:
//   - Control Plane: Tenant management, backups, monitoring
//   - Runtime: Database operations (KV, Graph, Vector, Memory, ML, etc.)
//
// Example usage:
//
//	client := akasha.NewClient("https://api.akasha.ooo", "your-api-key")
//	runtime := client.Runtime("https://my-instance.akasha.ooo")
//	result, err := runtime.KV().Get(ctx, "my-key")
package akasha

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Config holds configuration for the Akasha client.
type Config struct {
	BaseURL     string
	APIKey      string
	Timeout     time.Duration
	TenantID    string
	ReservoirID string
	AgentID     string
	DataspaceID string
}

// Client is the main Akasha SDK client.
type Client struct {
	config     Config
	httpClient *http.Client
}

// NewClient creates a new Akasha client.
func NewClient(baseURL, apiKey string) *Client {
	return &Client{
		config: Config{
			BaseURL: strings.TrimSuffix(baseURL, "/"),
			APIKey:  apiKey,
			Timeout: 30 * time.Second,
		},
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

// NewClientWithConfig creates a new Akasha client with custom configuration.
func NewClientWithConfig(cfg Config) *Client {
	if cfg.Timeout == 0 {
		cfg.Timeout = 30 * time.Second
	}
	cfg.BaseURL = strings.TrimSuffix(cfg.BaseURL, "/")
	return &Client{
		config:     cfg,
		httpClient: &http.Client{Timeout: cfg.Timeout},
	}
}

// ControlPlane returns a client for the Control Plane APIs.
func (c *Client) ControlPlane() *ControlPlaneClient {
	return &ControlPlaneClient{client: c}
}

// Runtime returns a client for Runtime APIs targeting a specific instance.
func (c *Client) Runtime(instanceURL string) *RuntimeClient {
	return &RuntimeClient{
		baseURL:    strings.TrimSuffix(instanceURL, "/"),
		token:      c.config.APIKey,
		httpClient: c.httpClient,
		namespace:  c.config,
	}
}

// Error represents an API error.
type Error struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Details any    `json:"details,omitempty"`
}

func (e *Error) Error() string {
	return fmt.Sprintf("akasha: %s (code %d)", e.Message, e.Code)
}

// doRequest performs an HTTP request with standard headers.
func (c *Client) doRequest(ctx context.Context, method, path string, body any) ([]byte, error) {
	url := c.config.BaseURL + path

	var reqBody io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshal request: %w", err)
		}
		reqBody = bytes.NewReader(data)
	}

	req, err := http.NewRequestWithContext(ctx, method, url, reqBody)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	if c.config.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.config.APIKey)
	}
	if c.config.TenantID != "" {
		req.Header.Set("X-Akasha-Tenant", c.config.TenantID)
	}
	if c.config.ReservoirID != "" {
		req.Header.Set("X-Akasha-Reservoir", c.config.ReservoirID)
	}
	if c.config.AgentID != "" {
		req.Header.Set("X-Akasha-Agent", c.config.AgentID)
	}
	if c.config.DataspaceID != "" {
		req.Header.Set("X-Akasha-Dataspace", c.config.DataspaceID)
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
