package miosa

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSomaParity_ComputerBrandingAndVoxl(t *testing.T) {
	var (
		gotCompBody    map[string]any
		gotRecordQuery string
		gotWaitBody    map[string]any
		reapplyCalled  bool
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/computers":
			_ = json.NewDecoder(r.Body).Decode(&gotCompBody)
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":"comp_1","name":"cliniciq","status":"running","size":"medium"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/computers/comp_1/desktop/record":
			gotRecordQuery = r.URL.RawQuery
			w.Header().Set("Content-Type", "video/mp4")
			_, _ = w.Write([]byte("MP4BYTES"))
		case r.Method == http.MethodPost && r.URL.Path == "/computers/comp_1/desktop/wait":
			_ = json.NewDecoder(r.Body).Decode(&gotWaitBody)
			_, _ = w.Write([]byte(`{"success":true,"mode":"damage","changed":true,"timed_out":false,"seq":12,"waited_ms":33,"waited_seconds":0.033}`))
		case r.Method == http.MethodPost && r.URL.Path == "/computers/comp_1/desktop/branding/reapply":
			reapplyCalled = true
			_, _ = w.Write([]byte(`{"status":"branding_reapplied","computer_id":"comp_1","receipt":{"ok":true}}`))
		default:
			http.Error(w, "unexpected "+r.Method+" "+r.URL.Path, http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c := NewClient("msk_test", WithBaseURL(srv.URL))
	ctx := context.Background()
	hide := true
	autoSusp := 900
	comp, err := c.Computers.Create(ctx, CreateComputerInput{
		Name:                "cliniciq",
		Runtime:             ComputerRuntimeSoma,
		Size:                SizeMedium,
		WorkspaceID:         "ws_1",
		ExternalWorkspaceID: "ext_ws_1",
		ExternalUserID:      "ext_u_1",
		AutoSuspendSec:      &autoSusp,
		Branding: &DesktopBranding{
			ProductName:  "ClinicIQ",
			AgentName:    "IQ Agent",
			LogoURL:      "https://cliniciq.example/logo.png",
			PrimaryColor: "#14b8a6",
			HideBranding: &hide,
			CustomDomain: "desk.cliniciq.example",
		},
	})
	if err != nil {
		t.Fatalf("Computers.Create: %v", err)
	}
	settings, _ := gotCompBody["settings"].(map[string]any)
	branding, _ := settings["desktop_branding"].(map[string]any)
	if gotCompBody["runtime"] != "soma" || branding["product_name"] != "ClinicIQ" || branding["hide_branding"] != true {
		t.Fatalf("unexpected computer create body: %+v", gotCompBody)
	}

	mp4, err := comp.Record(ctx, 4)
	if err != nil || string(mp4) != "MP4BYTES" || gotRecordQuery != "seconds=4" {
		t.Fatalf("Record: mp4=%q query=%q err=%v", string(mp4), gotRecordQuery, err)
	}

	since := uint64(11)
	wres, err := comp.DesktopWaitWithOptions(ctx, WaitInput{
		Mode:          "damage",
		WaitForChange: true,
		TimeoutMs:     5000,
		IdleMs:        200,
		Since:         &since,
	})
	if err != nil || wres.Mode != "damage" || !wres.Changed || gotWaitBody["timeout_ms"] != float64(5000) {
		t.Fatalf("DesktopWaitWithOptions: res=%+v body=%+v err=%v", wres, gotWaitBody, err)
	}

	bres, err := comp.ReapplyBranding(ctx)
	if err != nil || !reapplyCalled || bres["status"] != "branding_reapplied" {
		t.Fatalf("ReapplyBranding: res=%+v called=%v err=%v", bres, reapplyCalled, err)
	}
}

func TestSomaParity_WorkloadCapsAndScaleToZero(t *testing.T) {
	var (
		gotDBBody  map[string]any
		gotDBPatch map[string]any
		gotDepBody map[string]any
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/databases":
			_ = json.NewDecoder(r.Body).Decode(&gotDBBody)
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"data":{"id":"db_1","name":"app-db"}}`))
		case r.Method == http.MethodPatch && r.URL.Path == "/databases/db_1":
			_ = json.NewDecoder(r.Body).Decode(&gotDBPatch)
			_, _ = w.Write([]byte(`{"data":{"id":"db_1","name":"app-db"}}`))
		case r.Method == http.MethodPost && r.URL.Path == "/deployments":
			_ = json.NewDecoder(r.Body).Decode(&gotDepBody)
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"data":{"id":"dep_1","name":"web"}}`))
		default:
			http.Error(w, "unexpected "+r.Method+" "+r.URL.Path, http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c := NewClient("msk_test", WithBaseURL(srv.URL))
	ctx := context.Background()

	enabled := true
	diskAuto := true
	caps := &WorkloadCaps{
		Mode:         "breathable",
		Preset:       "medium",
		MinCPU:       1,
		MaxCPU:       4,
		MinMemoryMB:  1024,
		MaxMemoryMB:  8192,
		DiskAutosize: &diskAuto,
		MinDiskMB:    5120,
		MaxDiskMB:    40960,
	}
	s2z := &ScaleToZeroPolicy{Enabled: &enabled, IdleSeconds: 180}

	if _, err := c.Databases.Create(ctx, CreateDatabaseInput{
		Name:         "app-db",
		Engine:       "postgresql",
		WorkloadCaps: caps,
		ScaleToZero:  s2z,
	}); err != nil {
		t.Fatalf("Databases.Create: %v", err)
	}
	if _, err := c.Databases.Update(ctx, "db_1", UpdateDatabaseInput{ScaleToZero: s2z}); err != nil {
		t.Fatalf("Databases.Update: %v", err)
	}
	if _, err := c.Deployments.Create(ctx, CreateDeploymentInput{
		Name:         "web",
		WorkloadCaps: caps,
		ScaleToZero:  s2z,
	}); err != nil {
		t.Fatalf("Deployments.Create: %v", err)
	}
	if gotDBBody["workload_caps"] == nil || gotDBPatch["scale_to_zero"] == nil || gotDepBody["sleep"] == nil {
		t.Fatalf("missing workload_caps/scale_to_zero/sleep: db=%+v patch=%+v dep=%+v", gotDBBody, gotDBPatch, gotDepBody)
	}
}

func TestSomaParity_SandboxImageSnapshotExecAndDelete(t *testing.T) {
	var (
		gotSbxBody  map[string]any
		gotExecBody map[string]any
		snapDeleted bool
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/sandboxes":
			_ = json.NewDecoder(r.Body).Decode(&gotSbxBody)
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"data":{"id":"sbx_1","state":"running"}}`))
		case r.Method == http.MethodPost && r.URL.Path == "/sandboxes/sbx_1/exec":
			_ = json.NewDecoder(r.Body).Decode(&gotExecBody)
			_, _ = w.Write([]byte(`{"data":{"stdout":"ok","stderr":"","exit_code":0}}`))
		case r.Method == http.MethodDelete && r.URL.Path == "/snapshots/snap_9":
			snapDeleted = true
			_, _ = w.Write([]byte(`{"data":{"id":"snap_9","deleted":true}}`))
		default:
			http.Error(w, "unexpected "+r.Method+" "+r.URL.Path, http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c := NewClient("msk_test", WithBaseURL(srv.URL))
	ctx := context.Background()

	sbx, err := c.Sandboxes.Create(ctx, CreateSandboxInput{
		Runtime:    RuntimeSOMA,
		Image:      "ubuntu:24.04",
		SnapshotID: "snap_0",
	})
	if err != nil {
		t.Fatalf("Sandboxes.Create: %v", err)
	}
	if gotSbxBody["image"] != "ubuntu:24.04" || gotSbxBody["snapshot_id"] != "snap_0" {
		t.Fatalf("unexpected sandbox create body: %+v", gotSbxBody)
	}

	if _, err := c.Sandboxes.Exec(ctx, sbx.ID, ExecSandboxInput{Command: "echo hi", TimeoutSeconds: 600}); err != nil {
		t.Fatalf("sbx.Exec(600s): %v", err)
	}
	if gotExecBody["timeout"] != float64(600) {
		t.Fatalf("exec timeout body = %+v", gotExecBody)
	}

	if err := c.Snapshots.Delete(ctx, "snap_9"); err != nil || !snapDeleted {
		t.Fatalf("AccountSnapshots.Delete: deleted=%v err=%v", snapDeleted, err)
	}
}
