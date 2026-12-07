package miosa

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRegionalEndpointsCatalog(t *testing.T) {
	if got := RegionalEndpoint("us-east"); got != "https://run-us-east.miosa.ai" {
		t.Fatalf("us-east endpoint = %q", got)
	}
	if got := RegionalEndpoint("us-west"); got != "https://run-us-west.miosa.ai" {
		t.Fatalf("us-west endpoint = %q", got)
	}
	if got := RegionalEndpoint("us-mia"); got != "https://run-us-mia.miosa.ai" {
		t.Fatalf("us-mia endpoint = %q", got)
	}
	if got := RegionalEndpoint("us-east-va"); got != "https://api.miosa.ai" {
		t.Fatalf("us-east-va endpoint = %q", got)
	}
	if !SupportsDirectRegion("us-east") || !SupportsDirectRegion("us-west") || !SupportsDirectRegion("us-mia") {
		t.Fatal("expected us-east, us-west, and us-mia to support direct regional routing")
	}
	if SupportsDirectRegion("us-east-va") {
		t.Fatal("expected us-east-va not to use direct regional routing")
	}
}

func TestWithRegionAndEnvFallback(t *testing.T) {
	t.Setenv("MIOSA_REGION", "us-mia")
	c := NewClient("msk_u_test")
	if c.Region() != "us-mia" {
		t.Fatalf("env region = %q, want us-mia", c.Region())
	}
	c2 := NewClient("msk_u_test", WithRegion("us-west"))
	if c2.Region() != "us-west" {
		t.Fatalf("explicit region = %q, want us-west", c2.Region())
	}
}

func TestDirectRegionalSandboxLifecycleAndFallback(t *testing.T) {
	var regionalCalls []string
	var hostCalls []string
	var cpCalls []string

	hostSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hostCalls = append(hostCalls, r.Method+" "+r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/sandboxes/2f8a1b2c/exec":
			_, _ = w.Write([]byte(`{"stdout":"go-ok\n","stderr":"","exit_code":0,"duration_ms":3}`))
		case r.Method == http.MethodDelete && r.URL.Path == "/api/v1/sandboxes/2f8a1b2c":
			_, _ = w.Write([]byte(`{"cpu_ms":8,"lifetime_ms":22}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer hostSrv.Close()

	regionalSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		regionalCalls = append(regionalCalls, r.Method+" "+r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id":         "2f8a1b2c",
			"state":      "running",
			"runner_url": hostSrv.URL,
		})
	}))
	defer regionalSrv.Close()

	cpSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		cpCalls = append(cpCalls, r.Method+" "+r.URL.Path+":"+stringVal(body["region"]))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"data": map[string]any{
				"id":     "sbx_cp_1",
				"state":  "running",
				"region": body["region"],
			},
		})
	}))
	defer cpSrv.Close()

	c := NewClient("msk_u_test", WithBaseURL(cpSrv.URL+"/api/v1"), WithRegion("us-west"))
	c.regionalEndpointResolver = func(region string) string {
		if region == "us-west" {
			return regionalSrv.URL
		}
		return ""
	}

	ephemeral := false
	sb, err := c.Sandboxes.Create(context.Background(), CreateSandboxInput{Persistent: &ephemeral})
	if err != nil {
		t.Fatalf("direct Create failed: %v", err)
	}
	if sb.ID != "2f8a1b2c" || sb.Region != "us-west" {
		t.Fatalf("unexpected direct sandbox: %+v", sb)
	}

	execRes, err := c.Sandboxes.Exec(context.Background(), sb.ID, ExecSandboxInput{Command: "echo go-ok"})
	if err != nil {
		t.Fatalf("direct Exec failed: %v", err)
	}
	if execRes.Stdout != "go-ok\n" || execRes.ExitCode != 0 {
		t.Fatalf("unexpected direct exec result: %+v", execRes)
	}

	if err := c.Sandboxes.Delete(context.Background(), sb.ID); err != nil {
		t.Fatalf("direct Delete failed: %v", err)
	}

	if len(regionalCalls) != 1 || regionalCalls[0] != "POST /api/v1/sandboxes" {
		t.Fatalf("regional calls = %v", regionalCalls)
	}
	if len(hostCalls) != 2 || hostCalls[0] != "POST /api/v1/sandboxes/2f8a1b2c/exec" || hostCalls[1] != "DELETE /api/v1/sandboxes/2f8a1b2c" {
		t.Fatalf("host calls = %v", hostCalls)
	}

	// Persistent create inherits default region and routes via control plane.
	persistent := true
	cpSB, err := c.Sandboxes.Create(context.Background(), CreateSandboxInput{Persistent: &persistent})
	if err != nil {
		t.Fatalf("control-plane Create failed: %v", err)
	}
	if cpSB.ID != "sbx_cp_1" || cpSB.Region != "us-west" {
		t.Fatalf("unexpected control-plane sandbox: %+v", cpSB)
	}
	if len(cpCalls) != 1 || cpCalls[0] != "POST /api/v1/sandboxes:us-west" {
		t.Fatalf("cp calls = %v", cpCalls)
	}
}

func stringVal(v any) string {
	s, _ := v.(string)
	return s
}
