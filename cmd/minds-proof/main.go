// minds-proof: live remember/recall/update proof against the public gateway.
// Env: MINDS_API_KEY, MINDS_MIND_ID, PROOF_TAG.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	minds "github.com/l1feai/minds-go-sdk"
)

func main() {
	ctx := context.Background()
	tag := os.Getenv("PROOF_TAG")
	if tag == "" {
		tag = fmt.Sprintf("proof-go-%d", time.Now().Unix())
	}
	inst := minds.NewInstanceClient(minds.Options{})
	acct := minds.NewAccountClient(minds.Options{})
	fail := func(step string, err error) { fmt.Printf(`{"check":%q,"ok":false,"error":%q}`+"\n", step, err.Error()); os.Exit(1) }
	m, err := acct.GetMind(ctx, inst.Mind())
	if err != nil {
		fail("go.get_mind", err)
	}
	r, err := inst.Remember(ctx, tag+": the Go SDK remembers that the data team meets on Wednesdays.", &minds.RememberOptions{Tags: []string{tag, "go"}, Type: "Knowledge"})
	if err != nil {
		fail("go.remember", err)
	}
	var found *minds.Memory
	for i := 0; i < 20 && found == nil; i++ {
		rows, err := inst.Recall(ctx, tag+" data team meets Wednesdays", &minds.RecallOptions{Limit: 20})
		if err != nil {
			fail("go.recall", err)
		}
		for _, row := range rows {
			if strings.Contains(row.Content, tag) {
				row := row
				found = &row
			}
		}
		if found == nil {
			time.Sleep(1500 * time.Millisecond)
		}
	}
	if found == nil {
		fail("go.recall", fmt.Errorf("memory not recalled"))
	}
	if err := inst.UpdateMemory(ctx, r.ID, tag+": updated, the data team now meets on Thursdays.", ""); err != nil {
		fail("go.update", err)
	}
	got, err := inst.GetMemory(ctx, r.ID, "")
	if err != nil || !strings.Contains(got.Content, "Thursdays") {
		fail("go.get_after_update", fmt.Errorf("%v %+v", err, got))
	}
	_, err = acct.GetMind(ctx, "00000000-0000-4000-8000-000000000000")
	var e *minds.Error
	if err == nil || !strings.Contains(err.Error(), "HTTP") {
		fail("go.error_code", fmt.Errorf("expected a refusal, got %v", err))
	}
	_ = e
	out, _ := json.Marshal(map[string]any{"check": "go.all", "ok": true, "mind": m.MindID, "status": m.Status, "stored": r.ID, "recalled": found.ID, "refusal": err.Error(), "version": minds.Version})
	fmt.Println(string(out))
}
