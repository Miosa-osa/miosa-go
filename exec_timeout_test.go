package miosa

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestExecRequestTimeoutDerivation(t *testing.T) {
	if got := execRequestTimeout(120, nil, 0, 0); got != 135*time.Second {
		t.Fatalf("derived timeout for 120s = %v, want 135s", got)
	}
	if got := execRequestTimeout(120, nil, 0, 10*time.Second); got != 10*time.Second {
		t.Fatalf("explicit RequestTimeout = %v, want 10s", got)
	}
	wake := true
	if got := execRequestTimeout(120, &wake, 45_000, 0); got != 180*time.Second {
		t.Fatalf("derived timeout with auto_wake = %v, want 180s", got)
	}
}

func TestExecBashShAndIdempotencyKey(t *testing.T) {
	var gotBodies []map[string]any
	var gotIdem string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		gotBodies = append(gotBodies, body)
		if k := r.Header.Get("Idempotency-Key"); k != "" {
			gotIdem = k
		}
		_ = json.NewEncoder(w).Encode(ExecResult{Output: "ok", ExitCode: 0, Success: true})
	}))
	defer srv.Close()

	c := NewClient("msk_test", WithBaseURL(srv.URL), WithTimeout(2*time.Second))
	execSvc := &ExecService{client: c, computerID: "comp-1"}

	if _, err := execSvc.Bash(context.Background(), "echo hi", 90); err != nil {
		t.Fatalf("Bash: %v", err)
	}
	if _, err := execSvc.Sh(context.Background(), "echo posix", 10); err != nil {
		t.Fatalf("Sh: %v", err)
	}
	if _, err := execSvc.Run(context.Background(), ExecInput{
		Command:        "echo idem",
		Timeout:        120,
		IdempotencyKey: "exec-idem-1",
	}); err != nil {
		t.Fatalf("Run: %v", err)
	}

	if gotBodies[0]["shell"] != "bash" {
		t.Fatalf("Bash shell = %v, want bash", gotBodies[0]["shell"])
	}
	if gotBodies[1]["shell"] != "sh" {
		t.Fatalf("Sh shell = %v, want sh", gotBodies[1]["shell"])
	}
	if gotIdem != "exec-idem-1" {
		t.Fatalf("Idempotency-Key = %q, want exec-idem-1", gotIdem)
	}
}
