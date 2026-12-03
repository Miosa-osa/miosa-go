package miosa

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func strPtr(s string) *string { return &s }
func boolPtr(b bool) *bool    { return &b }
func intPtr(i int) *int       { return &i }

func TestParity202612_Sandboxes(t *testing.T) {
	var (
		sbCreateBody map[string]any
		sbPatchRaw   string
		sbExecBody   map[string]any
		sbForkCalled bool
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/sandboxes":
			_ = json.NewDecoder(r.Body).Decode(&sbCreateBody)
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"data":{"id":"sb_1","state":"running","cpu_tier":"dedicated","vcpus":8,"memory_gib":16}}`))
		case r.Method == http.MethodPatch && r.URL.Path == "/sandboxes/sb_1":
			var raw json.RawMessage
			_ = json.NewDecoder(r.Body).Decode(&raw)
			sbPatchRaw = string(raw)
			_, _ = w.Write([]byte(`{"data":{"id":"sb_1","state":"running","cpu_tier":"dedicated"}}`))
		case r.Method == http.MethodPost && r.URL.Path == "/sandboxes/sb_1/exec":
			_ = json.NewDecoder(r.Body).Decode(&sbExecBody)
			_, _ = w.Write([]byte(`{"data":{"stdout":"woke","stderr":"","exit_code":0}}`))
		case r.Method == http.MethodPost && r.URL.Path == "/sandboxes/sb_1/fork":
			sbForkCalled = true
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"data":{"id":"sb_2","state":"running","cpu_tier":"dedicated"}}`))
		default:
			http.Error(w, "unexpected "+r.Method+" "+r.URL.Path, http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c := NewClient("msk_test", WithBaseURL(srv.URL))
	ctx := context.Background()

	sb, err := c.Sandboxes.Create(ctx, CreateSandboxInput{
		CPUTier:       CPUTierDedicated,
		DedicatedVCPU: boolPtr(true),
		VCPUs:         8,
		MemoryGiB:     16,
		AutoWake:      boolPtr(true),
	})
	if err != nil {
		t.Fatalf("Sandboxes.Create: %v", err)
	}
	if sb.CPUTier != CPUTierDedicated || sb.VCPUs != 8 || sb.MemoryGiB != 16 {
		t.Fatalf("unexpected sandbox response: %+v", sb)
	}
	if sbCreateBody["cpu_tier"] != "dedicated" || sbCreateBody["vcpus"] != float64(8) || sbCreateBody["memory_gib"] != float64(16) || sbCreateBody["auto_wake"] != true {
		t.Fatalf("unexpected sandbox create body: %+v", sbCreateBody)
	}

	if _, err := c.PatchSandboxEnv(ctx, "sb_1", EnvPatch{"API_KEY": strPtr("secret"), "OLD_KEY": nil}); err != nil {
		t.Fatalf("PatchSandboxEnv: %v", err)
	}
	var sbPatchDecoded map[string]map[string]*string
	if err := json.Unmarshal([]byte(sbPatchRaw), &sbPatchDecoded); err != nil {
		t.Fatalf("unmarshal sandbox patch: %v", err)
	}
	if sbPatchDecoded["env"]["API_KEY"] == nil || *sbPatchDecoded["env"]["API_KEY"] != "secret" {
		t.Fatalf("expected API_KEY=secret in %s", sbPatchRaw)
	}
	if val, ok := sbPatchDecoded["env"]["OLD_KEY"]; !ok || val != nil {
		t.Fatalf("expected OLD_KEY=null in %s", sbPatchRaw)
	}

	execRes, err := c.Sandboxes.Exec(ctx, "sb_1", ExecSandboxInput{
		Command:           "echo woke",
		AutoWake:          boolPtr(true),
		AutoWakeTimeoutMS: 15000,
	})
	if err != nil || execRes.Stdout != "woke" {
		t.Fatalf("Sandboxes.Exec: res=%+v err=%v", execRes, err)
	}
	if sbExecBody["auto_wake"] != true || sbExecBody["auto_wake_timeout_ms"] != float64(15000) {
		t.Fatalf("unexpected sandbox exec body: %+v", sbExecBody)
	}

	forked, err := c.Sandboxes.ForkSandbox(ctx, "sb_1", PublicForkSandboxInput{})
	if err != nil || forked.ID != "sb_2" || !sbForkCalled {
		t.Fatalf("Sandboxes.ForkSandbox: forked=%+v called=%v err=%v", forked, sbForkCalled, err)
	}
}

func TestParity202612_Computers(t *testing.T) {
	var (
		compCreateBody  map[string]any
		compImageBody   map[string]any
		compPatchRaw    string
		compExecBody    map[string]any
		compCloneCalled bool
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/computers":
			_ = json.NewDecoder(r.Body).Decode(&compCreateBody)
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":"comp_1","name":"desk","status":"running","size":"custom","template_id":"cliniciq-desktop","cpu_tier":"eco","vcpus":4,"memory_gib":8,"cdp_url":"http://127.0.0.1:9222"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/computers/comp_1/image":
			_ = json.NewDecoder(r.Body).Decode(&compImageBody)
			_, _ = w.Write([]byte(`{"id":"comp_1","name":"desk","status":"running","size":"custom","template_id":"cliniciq-desktop-v2","cpu_tier":"eco","cdp_url":"http://127.0.0.1:9222"}`))
		case r.Method == http.MethodPatch && r.URL.Path == "/computers/comp_1":
			var raw json.RawMessage
			_ = json.NewDecoder(r.Body).Decode(&raw)
			compPatchRaw = string(raw)
			_, _ = w.Write([]byte(`{"id":"comp_1","name":"desk","status":"running","size":"custom","template_id":"cliniciq-desktop-v2","cpu_tier":"eco"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/computers/comp_1/exec":
			_ = json.NewDecoder(r.Body).Decode(&compExecBody)
			_, _ = w.Write([]byte(`{"output":"ok","exit_code":0,"success":true}`))
		case r.Method == http.MethodPost && r.URL.Path == "/computers/comp_1/clone":
			compCloneCalled = true
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"data":{"id":"comp_2","name":"desk-clone","status":"running"}}`))
		default:
			http.Error(w, "unexpected "+r.Method+" "+r.URL.Path, http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c := NewClient("msk_test", WithBaseURL(srv.URL))
	ctx := context.Background()

	comp, err := c.Computers.Create(ctx, CreateComputerInput{
		Name:       "desk",
		CPUTier:    CPUTierEco,
		VCPUs:      4,
		MemoryGiB:  8,
		TemplateID: "cliniciq-desktop",
		Env:        map[string]string{"NODE_ENV": "production"},
		AutoWake:   boolPtr(true),
	})
	if err != nil {
		t.Fatalf("Computers.Create: %v", err)
	}
	if comp.CPUTier != CPUTierEco || comp.TemplateID != "cliniciq-desktop" || comp.CDPURL != "http://127.0.0.1:9222" {
		t.Fatalf("unexpected computer response: %+v", comp.ComputerData)
	}
	settings, _ := compCreateBody["settings"].(map[string]any)
	if compCreateBody["template_id"] != "cliniciq-desktop" || settings["auto_wake"] != true {
		t.Fatalf("unexpected computer create body: %+v", compCreateBody)
	}

	if _, err := c.UpdateComputerImage(ctx, "comp_1", UpdateComputerImageInput{Image: "cliniciq-desktop-v2"}); err != nil {
		t.Fatalf("UpdateComputerImage: %v", err)
	}
	if compImageBody["template_id"] != "cliniciq-desktop-v2" {
		t.Fatalf("unexpected image update body: %+v", compImageBody)
	}

	if _, err := c.PatchComputerEnv(ctx, "comp_1", EnvPatch{"SECRET": strPtr("v"), "DROP": nil}); err != nil {
		t.Fatalf("PatchComputerEnv: %v", err)
	}
	var compPatchDecoded map[string]map[string]*string
	if err := json.Unmarshal([]byte(compPatchRaw), &compPatchDecoded); err != nil {
		t.Fatalf("unmarshal computer patch: %v", err)
	}
	if val, ok := compPatchDecoded["env"]["DROP"]; !ok || val != nil {
		t.Fatalf("expected DROP=null in %s", compPatchRaw)
	}

	if _, err := comp.Exec.Run(ctx, ExecInput{Command: "whoami", Timeout: 10, AutoWake: boolPtr(true), AutoWakeTimeoutMS: 20000}); err != nil {
		t.Fatalf("Exec.Run: %v", err)
	}
	if compExecBody["auto_wake"] != true || compExecBody["auto_wake_timeout_ms"] != float64(20000) {
		t.Fatalf("unexpected computer exec body: %+v", compExecBody)
	}

	cloned, err := c.Computers.Clone(ctx, "comp_1", map[string]any{"name": "desk-clone"})
	if err != nil || cloned.ID != "comp_2" || !compCloneCalled {
		t.Fatalf("Computers.Clone: cloned=%+v called=%v err=%v", cloned, compCloneCalled, err)
	}
}

func TestParity202612_DesktopJPEGAndActBatch(t *testing.T) {
	var (
		shotQuery  string
		regionBody map[string]any
		batchBody  map[string]any
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/computers/comp_1":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"comp_1","name":"desk","status":"running","size":"medium"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/computers/comp_1/desktop/screenshot":
			shotQuery = r.URL.RawQuery
			w.Header().Set("Content-Type", "image/jpeg")
			_, _ = w.Write([]byte{0xff, 0xd8, 0xff, 0xd9})
		case r.Method == http.MethodPost && r.URL.Path == "/computers/comp_1/desktop/screenshot/region":
			_ = json.NewDecoder(r.Body).Decode(&regionBody)
			w.Header().Set("Content-Type", "image/jpeg")
			_, _ = w.Write([]byte{0xff, 0xd8, 0xff, 0xd9})
		case r.Method == http.MethodPost && r.URL.Path == "/computers/comp_1/act/batch":
			_ = json.NewDecoder(r.Body).Decode(&batchBody)
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"status":"ok","completed":2,"duration_ms":25,"results":[{"index":0,"action":"click","status":"ok","duration_ms":10},{"index":1,"action":"type","status":"ok","duration_ms":15}],"screenshot_format":"jpeg"}`))
		default:
			http.Error(w, "unexpected "+r.Method+" "+r.URL.Path, http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c := NewClient("msk_test", WithBaseURL(srv.URL))
	ctx := context.Background()

	comp, err := c.Computers.Get(ctx, "comp_1")
	if err != nil {
		t.Fatalf("Computers.Get: %v", err)
	}

	shot, err := comp.ScreenshotWithOptions(ctx, ScreenshotOptions{Format: ScreenshotFormatJPEG, Quality: 75})
	if err != nil || len(shot) != 4 || shotQuery != "format=jpeg&quality=75" {
		t.Fatalf("ScreenshotWithOptions: len=%d query=%q err=%v", len(shot), shotQuery, err)
	}

	reg, err := comp.ScreenshotRegionWithOptions(ctx, 10, 20, 300, 200, ScreenshotOptions{Format: ScreenshotFormatJPEG, Quality: 85})
	if err != nil || len(reg) != 4 || regionBody["format"] != "jpeg" || regionBody["quality"] != float64(85) {
		t.Fatalf("ScreenshotRegionWithOptions: len=%d body=%+v err=%v", len(reg), regionBody, err)
	}

	batch, err := comp.ActBatch(ctx, []ActBatchAction{
		{Action: "click", X: intPtr(100), Y: intPtr(200)},
		{Action: "type", Text: "hello"},
	}, &ActBatchOptions{DelayMS: 25, Screenshot: true, Format: ScreenshotFormatJPEG, Quality: 80})
	if err != nil || batch.Completed != 2 || batch.ScreenshotFormat != ScreenshotFormatJPEG {
		t.Fatalf("ActBatch: res=%+v err=%v", batch, err)
	}
	if batchBody["delay_ms"] != float64(25) || batchBody["screenshot"] != true || batchBody["format"] != "jpeg" {
		t.Fatalf("unexpected batch body: %+v", batchBody)
	}
}

func TestParity202612_ComputerForkAndCustomSize(t *testing.T) {
	var (
		cloneHits      int
		forkBody       map[string]any
		customSbBody   map[string]any
		customCompBody map[string]any
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/computers/comp_1/clone":
			cloneHits++
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":"comp_clone","name":"desk-clone","status":"running","size":"small"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/computers/comp_1/fork":
			_ = json.NewDecoder(r.Body).Decode(&forkBody)
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"source_computer_id":"comp_1","checkpoint_id":"0123456789abcdef0123456789abcdef","count":2,"computers":[{"id":"comp_f1","name":"f-1","status":"running"},{"id":"comp_f2","name":"f-2","status":"running"}]}`))
		case r.Method == http.MethodPost && r.URL.Path == "/sandboxes":
			_ = json.NewDecoder(r.Body).Decode(&customSbBody)
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"data":{"id":"sb_custom","state":"running","vcpus":4,"memory_gib":8}}`))
		case r.Method == http.MethodPost && r.URL.Path == "/computers":
			_ = json.NewDecoder(r.Body).Decode(&customCompBody)
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":"comp_custom","name":"c","status":"running","size":"custom","vcpus":4,"memory_gib":8}`))
		default:
			http.Error(w, "unexpected "+r.Method+" "+r.URL.Path, http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c := NewClient("msk_test", WithBaseURL(srv.URL))
	ctx := context.Background()

	cloned, err := c.Computers.Clone(ctx, "comp_1", map[string]any{"name": "desk-clone"})
	if err != nil || cloned.ID != "comp_clone" || cloneHits != 1 {
		t.Fatalf("expected 1 POST for Clone, hits=%d cloned=%+v err=%v", cloneHits, cloned, err)
	}

	forked, err := c.Computers.Fork(ctx, "comp_1", ForkComputerInput{Name: "f", Count: 2, CheckpointID: "0123456789abcdef0123456789abcdef"})
	if err != nil || len(forked.Computers) != 2 || forkBody["count"] != float64(2) {
		t.Fatalf("Computers.Fork: res=%+v body=%+v err=%v", forked, forkBody, err)
	}

	if _, err := c.Sandboxes.Create(ctx, CreateSandboxInput{Size: SizeCustom, VCPUs: 4, MemoryGiB: 8}); err != nil {
		t.Fatalf("Sandboxes.Create with SizeCustom: %v", err)
	}
	if _, hasSize := customSbBody["size"]; hasSize {
		t.Fatalf("expected size omitted for custom sandbox, got %+v", customSbBody)
	}
	if _, err := c.Sandboxes.Create(ctx, CreateSandboxInput{Size: SizeSmall, VCPUs: 4, MemoryGiB: 8}); err == nil {
		t.Fatal("expected error combining named SizeSmall with VCPUs")
	}
	if _, err := c.Sandboxes.Create(ctx, CreateSandboxInput{VCPUs: 33, MemoryGiB: 8}); err == nil {
		t.Fatal("expected error for VCPUs > 32")
	}

	if _, err := c.Computers.Create(ctx, CreateComputerInput{Name: "c", Size: SizeCustom, VCPUs: 4, MemoryGiB: 8}); err != nil {
		t.Fatalf("Computers.Create with SizeCustom: %v", err)
	}
	if _, hasSize := customCompBody["size"]; hasSize {
		t.Fatalf("expected size omitted for custom computer, got %+v", customCompBody)
	}
}
