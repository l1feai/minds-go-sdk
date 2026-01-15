package akasha

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

// ControlPlaneClient provides access to the Control Plane APIs.
type ControlPlaneClient struct {
	client *Client
}

// Tenants returns a client for tenant management.
func (c *ControlPlaneClient) Tenants() *TenantClient {
	return &TenantClient{client: c.client}
}

// Backups returns a client for backup management.
func (c *ControlPlaneClient) Backups() *BackupClient {
	return &BackupClient{client: c.client}
}

// Monitoring returns a client for monitoring operations.
func (c *ControlPlaneClient) Monitoring() *MonitoringClient {
	return &MonitoringClient{client: c.client}
}

// ===========================================
// Tenant Types
// ===========================================

// TenantPlan represents the service tier.
type TenantPlan string

const (
	TenantPlanFree       TenantPlan = "free"
	TenantPlanPro        TenantPlan = "pro"
	TenantPlanEnterprise TenantPlan = "enterprise"
)

// TenantStatus represents the tenant state.
type TenantStatus string

const (
	TenantStatusProvisioning TenantStatus = "provisioning"
	TenantStatusActive       TenantStatus = "active"
	TenantStatusSuspended    TenantStatus = "suspended"
	TenantStatusDeleting     TenantStatus = "deleting"
)

// Tenant represents an Akasha tenant.
type Tenant struct {
	ID        string       `json:"id"`
	OrgID     string       `json:"org_id"`
	Name      string       `json:"name"`
	Plan      TenantPlan   `json:"plan"`
	Status    TenantStatus `json:"status"`
	Endpoint  string       `json:"endpoint"`
	Region    string       `json:"region,omitempty"`
	CreatedAt time.Time    `json:"created_at"`
	UpdatedAt time.Time    `json:"updated_at"`
}

// CreateTenantRequest is the request to create a tenant.
type CreateTenantRequest struct {
	OrgID  string     `json:"org_id"`
	Name   string     `json:"name"`
	Plan   TenantPlan `json:"plan"`
	Region string     `json:"region,omitempty"`
}

// UpdateTenantRequest is the request to update a tenant.
type UpdateTenantRequest struct {
	Name *string     `json:"name,omitempty"`
	Plan *TenantPlan `json:"plan,omitempty"`
}

// ListTenantsQuery holds query parameters for listing tenants.
type ListTenantsQuery struct {
	OrgID  string `json:"org_id,omitempty"`
	Status string `json:"status,omitempty"`
	Limit  int    `json:"limit,omitempty"`
	Offset int    `json:"offset,omitempty"`
}

// ListTenantsResponse is the response from listing tenants.
type ListTenantsResponse struct {
	Tenants []Tenant `json:"tenants"`
	Total   int      `json:"total"`
}

// ===========================================
// Tenant Client
// ===========================================

// TenantClient manages tenants.
type TenantClient struct {
	client *Client
}

// List returns all tenants matching the query.
func (c *TenantClient) List(ctx context.Context, query *ListTenantsQuery) (*ListTenantsResponse, error) {
	path := "/v1/tenants"
	if query != nil && query.OrgID != "" {
		path = fmt.Sprintf("/v1/tenants?org_id=%s", query.OrgID)
	}
	resp, err := c.client.doRequest(ctx, "GET", path, nil)
	if err != nil {
		return nil, err
	}
	var result ListTenantsResponse
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}
	return &result, nil
}

// Get returns a tenant by ID.
func (c *TenantClient) Get(ctx context.Context, tenantID string) (*Tenant, error) {
	resp, err := c.client.doRequest(ctx, "GET", "/v1/tenants/"+tenantID, nil)
	if err != nil {
		return nil, err
	}
	var result Tenant
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}
	return &result, nil
}

// Create creates a new tenant.
func (c *TenantClient) Create(ctx context.Context, req *CreateTenantRequest) (*Tenant, error) {
	resp, err := c.client.doRequest(ctx, "POST", "/v1/tenants", req)
	if err != nil {
		return nil, err
	}
	var result Tenant
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}
	return &result, nil
}

// Update updates a tenant.
func (c *TenantClient) Update(ctx context.Context, tenantID string, req *UpdateTenantRequest) (*Tenant, error) {
	resp, err := c.client.doRequest(ctx, "PATCH", "/v1/tenants/"+tenantID, req)
	if err != nil {
		return nil, err
	}
	var result Tenant
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}
	return &result, nil
}

// Delete deletes a tenant.
func (c *TenantClient) Delete(ctx context.Context, tenantID string) error {
	_, err := c.client.doRequest(ctx, "DELETE", "/v1/tenants/"+tenantID, nil)
	return err
}

// Start starts a suspended tenant.
func (c *TenantClient) Start(ctx context.Context, tenantID string) (*Tenant, error) {
	resp, err := c.client.doRequest(ctx, "POST", "/v1/tenants/"+tenantID+"/start", nil)
	if err != nil {
		return nil, err
	}
	var result Tenant
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}
	return &result, nil
}

// Stop suspends an active tenant.
func (c *TenantClient) Stop(ctx context.Context, tenantID string) (*Tenant, error) {
	resp, err := c.client.doRequest(ctx, "POST", "/v1/tenants/"+tenantID+"/stop", nil)
	if err != nil {
		return nil, err
	}
	var result Tenant
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}
	return &result, nil
}

// ===========================================
// Backup Types
// ===========================================

// Backup represents a tenant backup.
type Backup struct {
	BackupID    string    `json:"backup_id"`
	TenantID    string    `json:"tenant_id"`
	Name        string    `json:"name,omitempty"`
	Description string    `json:"description,omitempty"`
	SizeBytes   int64     `json:"size_bytes"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

// CreateBackupRequest is the request to create a backup.
type CreateBackupRequest struct {
	Name        string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
}

// ===========================================
// Backup Client
// ===========================================

// BackupClient manages backups.
type BackupClient struct {
	client *Client
}

// List returns all backups for a tenant.
func (c *BackupClient) List(ctx context.Context, tenantID string) ([]Backup, error) {
	resp, err := c.client.doRequest(ctx, "GET", "/v1/tenants/"+tenantID+"/backups", nil)
	if err != nil {
		return nil, err
	}
	var result struct {
		Backups []Backup `json:"backups"`
	}
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}
	return result.Backups, nil
}

// Create creates a new backup.
func (c *BackupClient) Create(ctx context.Context, tenantID string, req *CreateBackupRequest) (*Backup, error) {
	resp, err := c.client.doRequest(ctx, "POST", "/v1/tenants/"+tenantID+"/backups", req)
	if err != nil {
		return nil, err
	}
	var result Backup
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}
	return &result, nil
}

// Get returns a backup by ID.
func (c *BackupClient) Get(ctx context.Context, tenantID, backupID string) (*Backup, error) {
	resp, err := c.client.doRequest(ctx, "GET", "/v1/tenants/"+tenantID+"/backups/"+backupID, nil)
	if err != nil {
		return nil, err
	}
	var result Backup
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}
	return &result, nil
}

// Delete deletes a backup.
func (c *BackupClient) Delete(ctx context.Context, tenantID, backupID string) error {
	_, err := c.client.doRequest(ctx, "DELETE", "/v1/tenants/"+tenantID+"/backups/"+backupID, nil)
	return err
}

// Restore restores from a backup.
func (c *BackupClient) Restore(ctx context.Context, tenantID, backupID string) error {
	_, err := c.client.doRequest(ctx, "POST", "/v1/tenants/"+tenantID+"/backups/"+backupID+"/restore", nil)
	return err
}

// ===========================================
// Monitoring Types
// ===========================================

// HealthStatus represents system health.
type HealthStatus struct {
	Status    string            `json:"status"`
	Timestamp time.Time         `json:"timestamp"`
	Services  map[string]string `json:"services"`
}

// UsageMetrics represents usage data.
type UsageMetrics struct {
	TenantID string `json:"tenant_id"`
	Period   string `json:"period"`
	Usage    struct {
		StorageGB struct {
			Current float64 `json:"current"`
			Limit   float64 `json:"limit"`
		} `json:"storage_gb"`
		RequestsCount struct {
			Current int `json:"current"`
			Limit   int `json:"limit"`
		} `json:"requests_count"`
		BandwidthGB struct {
			Current float64 `json:"current"`
			Limit   float64 `json:"limit"`
		} `json:"bandwidth_gb"`
	} `json:"usage"`
}

// MetricsSnapshot represents performance metrics.
type MetricsSnapshot struct {
	Timestamp time.Time         `json:"timestamp"`
	Metrics   map[string]any    `json:"metrics"`
}

// ===========================================
// Monitoring Client
// ===========================================

// MonitoringClient provides monitoring operations.
type MonitoringClient struct {
	client *Client
}

// Health returns the health status of a tenant.
func (c *MonitoringClient) Health(ctx context.Context, tenantID string) (*HealthStatus, error) {
	resp, err := c.client.doRequest(ctx, "GET", "/v1/tenants/"+tenantID+"/health", nil)
	if err != nil {
		return nil, err
	}
	var result HealthStatus
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}
	return &result, nil
}

// Usage returns usage metrics for a tenant.
func (c *MonitoringClient) Usage(ctx context.Context, tenantID string) (*UsageMetrics, error) {
	resp, err := c.client.doRequest(ctx, "GET", "/v1/tenants/"+tenantID+"/usage", nil)
	if err != nil {
		return nil, err
	}
	var result UsageMetrics
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}
	return &result, nil
}

// Metrics returns performance metrics for a tenant.
func (c *MonitoringClient) Metrics(ctx context.Context, tenantID string) (*MetricsSnapshot, error) {
	resp, err := c.client.doRequest(ctx, "GET", "/v1/tenants/"+tenantID+"/metrics", nil)
	if err != nil {
		return nil, err
	}
	var result MetricsSnapshot
	if err := json.Unmarshal(resp, &result); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}
	return &result, nil
}
