package minds

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestRememberRecallUpdateAndErrors(t *testing.T) {
	var lastUpdate map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("authorization") != "Bearer k" {
			w.WriteHeader(401)
			return
		}
		switch {
		case r.Method == "POST" && r.URL.Path == "/v1/minds/memory/episodic":
			_, _ = w.Write([]byte(`{"id":"11111111-1111-4111-8111-111111111111"}`))
		case r.Method == "POST" && r.URL.Path == "/v1/minds/search":
			_, _ = w.Write([]byte(`[{"id":"e1","content":"Riley prefers email","timestamp":"2026-12-02T10:00:00Z","event_type":"Knowledge","tags":["riley"]},{"id":"e2","content":"lunch","timestamp":"2026-12-01T10:00:00Z","event_type":"Context","tags":[]}]`))
		case r.Method == "PUT":
			_ = json.NewDecoder(r.Body).Decode(&lastUpdate)
			_, _ = w.Write([]byte(`{}`))
		case r.Method == "DELETE":
			w.WriteHeader(403)
			_, _ = w.Write([]byte(`{"error":{"type":"forbidden","code":"MIND_DELETE_NOT_OWNER","message":"only the creating key or an org owner may delete","request_id":"req-1"}}`))
		default:
			w.WriteHeader(404)
		}
	}))
	defer srv.Close()
	ctx := context.Background()
	inst := NewInstanceClient(Options{APIKey: "k", Mind: "22222222-2222-4222-8222-222222222222", BaseURL: srv.URL})
	r, err := inst.Remember(ctx, "Riley prefers email", &RememberOptions{Tags: []string{"riley"}})
	if err != nil || r.ID == "" || r.EventID == "" {
		t.Fatalf("remember: %v %+v", err, r)
	}
	rows, err := inst.Recall(ctx, "riley", &RecallOptions{Tags: []string{"riley"}})
	if err != nil || len(rows) != 1 || rows[0].Content != "Riley prefers email" {
		t.Fatalf("recall: %v %+v", err, rows)
	}
	if err := inst.UpdateMemory(ctx, "33333333-3333-4333-8333-333333333333", "new", ""); err != nil || lastUpdate["event_id"] != "33333333-3333-4333-8333-333333333333" {
		t.Fatalf("update must send event_id = storage id: %v %+v", err, lastUpdate)
	}
	acct := NewAccountClient(Options{APIKey: "k", BaseURL: srv.URL})
	_, err = acct.DeleteMind(ctx, "", 1)
	if !IsCode(err, "MIND_REQUIRED") {
		t.Fatalf("delete without id must refuse locally, got %v", err)
	}
	_, err = acct.DeleteMind(ctx, "44444444-4444-4444-8444-444444444444", 3)
	if !IsCode(err, "MIND_DELETE_NOT_OWNER") || !strings.Contains(err.Error(), "req-1") {
		t.Fatalf("API code must surface, got %v", err)
	}
	if len(Operations("graph cypher")) == 0 || len(Operations("")) < 150 {
		t.Fatalf("operation catalog too small: %d", len(Operations("")))
	}
}

func TestLifecycleNotRetriedAndUsageBounds(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" && strings.HasSuffix(r.URL.Path, "/stop") {
			calls++
			w.WriteHeader(503)
			return
		}
		w.WriteHeader(404)
	}))
	defer srv.Close()
	acct := NewAccountClient(Options{APIKey: "k", BaseURL: srv.URL})
	_, err := acct.StopMind(context.Background(), "44444444-4444-4444-8444-444444444444", 2)
	if calls != 1 {
		t.Fatalf("stop must not be retried automatically, sent %d times (%v)", calls, err)
	}
	var e *Error
	if !errors.As(err, &e) || e.IdempotencyKey == "" {
		t.Fatalf("keyed write error must carry its idempotency key: %v", err)
	}
	if err := acct.Usage(context.Background(), time.Now(), time.Time{}, nil); !IsCode(err, "INVALID_REQUEST") {
		t.Fatalf("usage with only from must refuse locally, got %v", err)
	}
}
