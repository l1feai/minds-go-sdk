package minds

import (
	"context"
	"net/url"
	"strconv"
	"time"
)

// MindInfo is a Mind's state as the controller reports it.
type MindInfo struct {
	MindID             string   `json:"mind_id"`
	Name               string   `json:"name"`
	OrganizationID     string   `json:"organization_id"`
	ProjectID          string   `json:"project_id"`
	Plan               string   `json:"plan"`
	Status             string   `json:"status"`
	DesiredState       string   `json:"desired_state"`
	ObservedState      string   `json:"observed_state"`
	DesiredGeneration  int64    `json:"desired_generation"`
	ObservedGeneration int64    `json:"observed_generation"`
	Services           []string `json:"services"`
	ErrorCode          *string  `json:"error_code"`
	CreatedAt          string   `json:"created_at"`
	UpdatedAt          string   `json:"updated_at"`
}

// MindList is one page of ListMinds.
type MindList struct {
	Items         []MindInfo `json:"items"`
	NextCursor    *string    `json:"next_cursor"`
	ContextSHA256 string     `json:"context_sha256"`
}

// CreateOptions are optional fields for CreateMind.
type CreateOptions struct {
	Plan           string   // free (default) or pro
	ProfileID      string   // F1, D1, D2
	Services       []string // engine groups; kv and memory always run
	IdempotencyKey string   // default a new UUID v4; a failed create's *Error carries the key to retry with
	// Wait > 0 polls until the Mind is ready, up to this long.
	Wait time.Duration
}

// AccountClient administers Minds: lifecycle, usage and profiles.
type AccountClient struct{ *Client }

// NewAccountClient returns a client for administration.
func NewAccountClient(o Options) *AccountClient { return &AccountClient{NewClient(o)} }

// ListMinds lists the organization's Minds (limit 1-100; after = the previous NextCursor).
func (c *AccountClient) ListMinds(ctx context.Context, limit int, after string) (*MindList, error) {
	q := url.Values{}
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	if after != "" {
		q.Set("after", after)
	}
	var out MindList
	return &out, c.Call(ctx, "minds_listMinds", CallInput{Query: q}, &out)
}

// GetMind reads one Mind.
func (c *AccountClient) GetMind(ctx context.Context, mindID string) (*MindInfo, error) {
	if mindID == "" {
		return nil, &Error{Code: "MIND_REQUIRED", Message: "GetMind needs a Mind id"}
	}
	var out MindInfo
	return &out, c.Call(ctx, "minds_getMind", CallInput{Path: map[string]string{"mind_id": mindID}}, &out)
}

// CreateMind creates a Mind. It reads the creation context itself.
func (c *AccountClient) CreateMind(ctx context.Context, name string, o *CreateOptions) (*MindInfo, error) {
	if o == nil {
		o = &CreateOptions{}
	}
	list, err := c.ListMinds(ctx, 1, "")
	if err != nil {
		return nil, err
	}
	if list.ContextSHA256 == "" {
		return nil, &Error{Code: "NO_CREATION_CONTEXT", Message: "the Minds list returned no context_sha256; this key cannot create Minds"}
	}
	body := map[string]any{"name": name}
	if o.Plan != "" {
		body["plan"] = o.Plan
	}
	if o.ProfileID != "" {
		body["profile_id"] = o.ProfileID
	}
	if len(o.Services) > 0 {
		body["services"] = o.Services
	}
	var out MindInfo
	if err := c.Call(ctx, "minds_createMind", CallInput{Body: body, Headers: map[string]string{
		"idempotency-key": firstNonEmpty(o.IdempotencyKey, NewUUID()), "x-genesis-minds-creation-context": list.ContextSHA256}}, &out); err != nil {
		return nil, err
	}
	if o.Wait > 0 {
		return c.WaitReady(ctx, out.MindID, o.Wait)
	}
	return &out, nil
}

// WaitReady polls until the Mind is ready.
func (c *AccountClient) WaitReady(ctx context.Context, mindID string, timeout time.Duration) (*MindInfo, error) {
	end := time.Now().Add(timeout)
	delay := time.Second
	for {
		m, err := c.GetMind(ctx, mindID)
		if err != nil {
			return nil, err
		}
		if m.Status == "ready" || m.ObservedState == "running" {
			return m, nil
		}
		if m.Status == "failed" || m.Status == "deleted" {
			return m, &Error{Code: "MIND_NOT_READY", Message: "Mind " + mindID + " is " + m.Status}
		}
		if time.Now().After(end) {
			return m, &Error{Code: "TIMEOUT", Message: "Mind " + mindID + " was not ready in time (status " + m.Status + ")"}
		}
		sleep(ctx, delay)
		if ctx.Err() != nil {
			return m, ctx.Err()
		}
		delay = min(delay*3/2, 5*time.Second)
	}
}

func (c *AccountClient) lifecycle(ctx context.Context, op, mindID string, gen int64, extra map[string]any) (*MindInfo, error) {
	if mindID == "" {
		return nil, &Error{Code: "MIND_REQUIRED", Message: op + " needs an explicit Mind id"}
	}
	if gen == 0 {
		m, err := c.GetMind(ctx, mindID)
		if err != nil {
			return nil, err
		}
		gen = m.DesiredGeneration
	}
	in := CallInput{Path: map[string]string{"mind_id": mindID}, Headers: map[string]string{"idempotency-key": NewUUID()}}
	if op == "minds_deleteMind" {
		in.Query = url.Values{"expected_generation": {strconv.FormatInt(gen, 10)}}
	} else {
		body := map[string]any{"expected_generation": gen}
		for k, v := range extra {
			body[k] = v
		}
		in.Body = body
	}
	var out MindInfo
	return &out, c.Call(ctx, op, in, &out)
}

// ResumeMind starts a stopped Mind (gen 0 = read the current generation).
func (c *AccountClient) ResumeMind(ctx context.Context, mindID string, gen int64) (*MindInfo, error) {
	return c.lifecycle(ctx, "minds_resumeMind", mindID, gen, nil)
}

// StopMind stops a running Mind; its data is kept.
func (c *AccountClient) StopMind(ctx context.Context, mindID string, gen int64) (*MindInfo, error) {
	return c.lifecycle(ctx, "minds_stopMind", mindID, gen, nil)
}

// DeleteMind deletes a Mind; its data is archived.
func (c *AccountClient) DeleteMind(ctx context.Context, mindID string, gen int64) (*MindInfo, error) {
	return c.lifecycle(ctx, "minds_deleteMind", mindID, gen, nil)
}

// ResizeMind moves a Pro Mind to another profile (needs minds:manage).
func (c *AccountClient) ResizeMind(ctx context.Context, mindID, profileID string, gen int64) (*MindInfo, error) {
	return c.lifecycle(ctx, "minds_resizeMind", mindID, gen, map[string]any{"profile_id": profileID})
}

// Usage reads Minds usage (zero times = the last 24 hours).
func (c *AccountClient) Usage(ctx context.Context, from, to time.Time, out any) error {
	q := url.Values{}
	// With neither bound the gateway answers for the last 24 hours; it needs both or neither.
	if !from.IsZero() || !to.IsZero() {
		if from.IsZero() || to.IsZero() {
			return &Error{Code: "INVALID_REQUEST", OperationID: "minds_getUsage", Message: "Usage needs both from and to, or neither (the last 24 hours)"}
		}
		q.Set("from", from.UTC().Format(time.RFC3339Nano))
		q.Set("to", to.UTC().Format(time.RFC3339Nano))
	}
	return c.Call(ctx, "minds_getUsage", CallInput{Query: q}, out)
}

// Profiles lists the Mind sizes and where each is offered.
func (c *AccountClient) Profiles(ctx context.Context, out any) error {
	return c.Call(ctx, "minds_listProfiles", CallInput{}, out)
}
