// Package minds is the Go SDK for Minds, the OneOS memory service.
//
// Every call goes through the public OneOS API gateway (https://os.one.ml/api) with an
// organization API key, the same path every developer gets.
//
//	inst := minds.NewInstanceClient(minds.Options{})   // MINDS_API_KEY, MINDS_MIND_ID
//	m, _ := inst.Remember(ctx, "Riley prefers email", &minds.RememberOptions{Tags: []string{"riley"}})
//	rows, _ := inst.Recall(ctx, "how should I contact Riley?", nil)
//
// Use the InstanceClient for data and memory (remember, recall, key-value, SQL, graph,
// inference) and the AccountClient for administration (Minds lifecycle, usage, profiles).
// Client.Call reaches every one of the Minds operations by its operation id.
package minds

import (
	"bytes"
	"context"
	"crypto/rand"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Version of this SDK.
const Version = "0.1.0"

const maxAnswer = 32 << 20

// DefaultBaseURL is the public OneOS API gateway.
const DefaultBaseURL = "https://os.one.ml/api"

//go:embed operations.json
var operationsJSON []byte

// Operation describes one Minds API operation.
type Operation struct {
	ID      string  `json:"id"`
	Method  string  `json:"method"`
	Path    string  `json:"path"`
	Params  []Param `json:"params"`
	Body    *struct {
		Required bool `json:"required"`
	} `json:"body,omitempty"`
	Summary string `json:"summary"`
}

// Param is one path, query or header parameter of an Operation.
type Param struct {
	In       string `json:"in"`
	Name     string `json:"name"`
	Required bool   `json:"required"`
}

var operations = func() map[string]Operation {
	var list []Operation
	if err := json.Unmarshal(operationsJSON, &list); err != nil {
		panic("minds: bad embedded operation catalog: " + err.Error())
	}
	m := make(map[string]Operation, len(list))
	for _, o := range list {
		m[o.ID] = o
	}
	return m
}()

// Operations lists the Minds operations whose id, summary or path contain every word of search.
func Operations(search string) []Operation {
	words := strings.Fields(strings.ToLower(search))
	var out []Operation
	for _, o := range operations {
		hay := strings.ToLower(o.ID + " " + o.Summary + " " + o.Path)
		ok := true
		for _, w := range words {
			if !strings.Contains(hay, w) {
				ok = false
				break
			}
		}
		if ok {
			out = append(out, o)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// Error is an answer the Minds API refused, or a transport failure (Status 0).
// Code is the API's own code, for example MIND_NOT_READY, SCOPE_MISSING or MIND_DELETE_NOT_OWNER.
type Error struct {
	Status      int
	Code        string
	Message     string
	RequestID   string
	OperationID string
	// Outcome is "unknown" when a write may or may not have happened.
	Outcome string
	// IdempotencyKey is the key a keyed write was sent with; retry an unknown outcome with the same key.
	IdempotencyKey string
	Body           json.RawMessage
	// Err is the underlying cause (for example context.DeadlineExceeded), for errors.Is.
	Err error
}

// Unwrap returns the underlying cause.
func (e *Error) Unwrap() error { return e.Err }

func (e *Error) Error() string {
	if e.RequestID != "" {
		return fmt.Sprintf("minds: %s (HTTP %d, request %s)", e.Message, e.Status, e.RequestID)
	}
	return fmt.Sprintf("minds: %s (HTTP %d)", e.Message, e.Status)
}

// IsCode reports whether err is a Minds *Error with the given code.
func IsCode(err error, code string) bool {
	var e *Error
	return errors.As(err, &e) && e.Code == code
}

// Options configure a client. Zero values read the environment.
type Options struct {
	// APIKey is an organization API key. Env: MINDS_API_KEY, then GENESIS_API_KEY.
	APIKey string
	// Mind is the default Mind id for memory and engine calls. Env: MINDS_MIND_ID.
	Mind string
	// BaseURL of the gateway. Env: MINDS_BASE_URL. Default https://os.one.ml/api.
	BaseURL string
	// HTTPClient to use; default has a 30 s timeout and never follows redirects.
	HTTPClient *http.Client
	// MaxRetries for reads and idempotent writes on 429/502/503/504 (default 2).
	MaxRetries *int
	// UserAgent suffix.
	UserAgent string
}

// Client is the shared transport; InstanceClient and AccountClient embed it.
type Client struct {
	apiKey     string
	mind       string
	baseURL    string
	http       *http.Client
	maxRetries int
	ua         string
}

func firstNonEmpty(v ...string) string {
	for _, s := range v {
		if s != "" {
			return s
		}
	}
	return ""
}

// NewClient builds the shared transport.
func NewClient(o Options) *Client {
	c := &Client{
		apiKey:  firstNonEmpty(o.APIKey, os.Getenv("MINDS_API_KEY"), os.Getenv("GENESIS_API_KEY")),
		mind:    firstNonEmpty(o.Mind, os.Getenv("MINDS_MIND_ID")),
		baseURL: strings.TrimRight(firstNonEmpty(o.BaseURL, os.Getenv("MINDS_BASE_URL"), DefaultBaseURL), "/"),
		http:    o.HTTPClient,
		ua:      "minds-go-sdk/" + Version,
	}
	if o.UserAgent != "" {
		c.ua += " " + o.UserAgent
	}
	if c.http == nil {
		c.http = &http.Client{Timeout: 30 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	}
	c.maxRetries = 2
	if o.MaxRetries != nil {
		c.maxRetries = *o.MaxRetries
	}
	return c
}

// Mind returns the client's default Mind id.
func (c *Client) Mind() string { return c.mind }

// CallInput is the input to Client.Call.
type CallInput struct {
	Path    map[string]string
	Query   url.Values
	Body    any
	Headers map[string]string
}

var noRetry = map[string]bool{"minds_deleteMind": true, "minds_resumeMind": true, "minds_stopMind": true, "minds_resizeMind": true, "minds_setScaling": true}

var lifecycle = map[string]bool{"minds_createMind": true, "minds_deleteMind": true, "minds_resumeMind": true, "minds_stopMind": true, "minds_resizeMind": true, "minds_setScaling": true}

// Call invokes any Minds operation by id and decodes the JSON answer into out (which may be nil).
func (c *Client) Call(ctx context.Context, operationID string, in CallInput, out any) error {
	op, ok := operations[operationID]
	if !ok {
		return &Error{Code: "UNKNOWN_OPERATION", OperationID: operationID, Message: fmt.Sprintf("unknown Minds operation %q; minds.Operations(\"words\") lists them", operationID)}
	}
	path := op.Path
	for _, p := range op.Params {
		if p.In != "path" {
			continue
		}
		v := in.Path[p.Name]
		if v == "" && p.Name == "mind_id" && op.Method != http.MethodDelete && !lifecycle[op.ID] {
			v = c.mind
		}
		if v == "" {
			return &Error{Code: "INVALID_REQUEST", OperationID: operationID, Message: fmt.Sprintf("%s needs path parameter %q", operationID, p.Name)}
		}
		path = strings.ReplaceAll(path, "{"+p.Name+"}", url.PathEscape(v))
	}
	if q := in.Query.Encode(); q != "" {
		path += "?" + q
	}
	if c.apiKey == "" {
		return &Error{Status: 401, Code: "API_KEY_REQUIRED", OperationID: operationID, Message: "no API key: set Options.APIKey or MINDS_API_KEY (create one at https://os.one.ml under API keys)"}
	}
	var body []byte
	if in.Body != nil {
		b, err := json.Marshal(in.Body)
		if err != nil {
			return &Error{Code: "INVALID_REQUEST", OperationID: operationID, Message: "body: " + err.Error()}
		}
		body = b
	}
	// Reads retry; of the keyed writes only create may repeat with its key. Resume/stop/delete/resize never auto-retry (API rule).
	idempotent := op.Method == http.MethodGet || (in.Headers["idempotency-key"] != "" && !noRetry[op.ID])
	write := op.Method != http.MethodGet
	key := in.Headers["idempotency-key"]
	for attempt := 0; ; attempt++ {
		req, err := http.NewRequestWithContext(ctx, op.Method, c.baseURL+path, bytes.NewReader(body))
		if err != nil {
			return &Error{Code: "INVALID_REQUEST", OperationID: operationID, Message: err.Error()}
		}
		req.Header.Set("authorization", "Bearer "+c.apiKey)
		req.Header.Set("accept", "application/json")
		req.Header.Set("user-agent", c.ua)
		if body != nil {
			req.Header.Set("content-type", "application/json")
		}
		for k, v := range in.Headers {
			req.Header.Set(k, v)
		}
		res, err := c.http.Do(req)
		if err != nil {
			if ctx.Err() == nil && attempt < c.maxRetries && idempotent {
				if sleep(ctx, backoff(attempt, "")); ctx.Err() == nil {
					continue
				}
			}
			cause := err
			if ctx.Err() != nil {
				cause = ctx.Err()
			}
			e := &Error{Code: "TRANSPORT_ERROR", OperationID: operationID, Message: operationID + " did not get an answer: " + cause.Error(), Err: cause, IdempotencyKey: key}
			if write {
				e.Outcome = "unknown"
			}
			return e
		}
		raw, _ := io.ReadAll(io.LimitReader(res.Body, maxAnswer+1))
		res.Body.Close()
		if len(raw) > maxAnswer {
			return &Error{Status: res.StatusCode, Code: "ANSWER_TOO_LARGE", OperationID: operationID, Message: fmt.Sprintf("the answer is larger than %d MiB; narrow the query or page through it", maxAnswer>>20)}
		}
		if res.StatusCode >= 200 && res.StatusCode < 300 {
			if out == nil || len(raw) == 0 {
				return nil
			}
			if err := json.Unmarshal(raw, out); err != nil {
				return &Error{Status: res.StatusCode, Code: "INVALID_RESPONSE", OperationID: operationID, Message: "could not decode the answer: " + err.Error(), Body: raw}
			}
			return nil
		}
		if (res.StatusCode == 429 || res.StatusCode == 502 || res.StatusCode == 503 || res.StatusCode == 504) && idempotent && attempt < c.maxRetries {
			if sleep(ctx, backoff(attempt, res.Header.Get("retry-after"))); ctx.Err() == nil {
				continue
			}
			return &Error{Status: res.StatusCode, Code: "CANCELLED", OperationID: operationID, Message: operationID + " was cancelled while waiting to retry", Err: ctx.Err(), IdempotencyKey: key}
		}
		var env struct {
			Error struct {
				Code      string `json:"code"`
				Message   string `json:"message"`
				RequestID string `json:"request_id"`
				Outcome   string `json:"outcome"`
			} `json:"error"`
		}
		_ = json.Unmarshal(raw, &env)
		e := &Error{Status: res.StatusCode, Code: env.Error.Code, RequestID: firstNonEmpty(env.Error.RequestID, res.Header.Get("x-request-id")), OperationID: operationID, Outcome: env.Error.Outcome, Body: raw, IdempotencyKey: key}
		if e.Outcome == "" && write && (res.StatusCode == 502 || res.StatusCode == 504) {
			e.Outcome = "unknown"
		}
		if e.Code == "" {
			e.Code = "HTTP_" + strconv.Itoa(res.StatusCode)
		}
		e.Message = e.Code
		if env.Error.Message != "" {
			e.Message = e.Code + ": " + env.Error.Message
		}
		return e
	}
}

func backoff(attempt int, retryAfter string) time.Duration {
	if s, err := strconv.Atoi(retryAfter); err == nil && s >= 0 {
		return min(time.Duration(s)*time.Second, 10*time.Second)
	}
	return time.Duration(400<<attempt) * time.Millisecond
}

func sleep(ctx context.Context, d time.Duration) {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
	case <-t.C:
	}
}

// NewUUID returns a random UUID v4.
func NewUUID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
