package miosa_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	miosa "github.com/Miosa-osa/miosa-go/v2"
)

func TestRuntimesListParsesContractAndGateState(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/sandboxes/runtimes", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("method = %s, want GET", r.Method)
		}
		writeJSON(w, http.StatusOK, map[string]interface{}{
			"data": []map[string]interface{}{
				{
					"id": "firecracker", "runtime_profile": "standard", "label": "Firecracker",
					"description": "Full microVM. The default for every size and template.",
					"default":     true, "available": true, "unavailable_reason": nil,
					"capabilities": map[string]interface{}{
						"browser": true, "network_egress": true, "persistence": true, "pause": true, "gpu": false,
						"max_shape": map[string]interface{}{"cpu_count": 16, "memory_mb": 32768, "disk_size_mb": 81920},
					},
				},
				{
					"id": "soma", "runtime_profile": "soma", "label": "SOMA",
					"description": "Fastest start for supported Linux sandbox images.",
					"default":     false, "available": false, "unavailable_reason": "GLOBAL_GATE_CLOSED",
					"capabilities": map[string]interface{}{
						"browser": false, "network_egress": false, "persistence": false, "pause": true, "gpu": false,
						"max_shape": map[string]interface{}{"cpu_count": 8, "memory_mb": 16384, "disk_size_mb": 40960},
					},
				},
				{
					"id": "auto", "runtime_profile": "auto", "label": "Auto",
					"description": "Let the platform pick the best runtime for the request.",
					"default":     false, "available": true, "unavailable_reason": nil,
					"capabilities": map[string]interface{}{
						"browser": true, "network_egress": true, "persistence": true, "pause": true, "gpu": false,
						"max_shape": map[string]interface{}{"cpu_count": 16, "memory_mb": 32768, "disk_size_mb": 81920},
					},
				},
			},
		})
	})

	client := newTestClient(t, mux)
	runtimes, err := client.Runtimes.List(context.Background())
	if err != nil {
		t.Fatalf("Runtimes.List: %v", err)
	}
	if len(runtimes) != 3 {
		t.Fatalf("got %d runtimes, want 3", len(runtimes))
	}

	firecracker := runtimes[0]
	if firecracker.ID != "firecracker" || firecracker.RuntimeProfile != "standard" {
		t.Fatalf("firecracker identity = %q/%q", firecracker.ID, firecracker.RuntimeProfile)
	}
	if !firecracker.Default || !firecracker.Available {
		t.Fatalf("firecracker must be the available default: %+v", firecracker)
	}
	if firecracker.UnavailableReason != nil {
		t.Fatalf("available runtime must have a nil reason, got %q", *firecracker.UnavailableReason)
	}
	shape := firecracker.Capabilities.MaxShape
	if !firecracker.Capabilities.Browser || !firecracker.Capabilities.Pause || firecracker.Capabilities.GPU {
		t.Fatalf("firecracker capabilities = %+v", firecracker.Capabilities)
	}
	if shape.CPUCount != 16 || shape.MemoryMB != 32768 || shape.DiskSizeMB != 81920 {
		t.Fatalf("firecracker max shape = %+v", shape)
	}

	soma := runtimes[1]
	if soma.ID != "soma" || soma.RuntimeProfile != "soma" || soma.Default {
		t.Fatalf("soma identity = %+v", soma)
	}
	if soma.Available {
		t.Fatal("soma gate is closed in the contract response")
	}
	if soma.UnavailableReason == nil || *soma.UnavailableReason != "GLOBAL_GATE_CLOSED" {
		t.Fatalf("soma unavailable reason = %v", soma.UnavailableReason)
	}
	if soma.Capabilities.Browser || soma.Capabilities.NetworkEgress || soma.Capabilities.Persistence {
		t.Fatalf("soma must not advertise browser, egress, or persistence: %+v", soma.Capabilities)
	}

	auto := runtimes[2]
	if auto.ID != "auto" || auto.RuntimeProfile != "auto" || !auto.Available || auto.UnavailableReason != nil {
		t.Fatalf("auto = %+v", auto)
	}
}

func TestSandboxesCreateMapsRuntimeSelectorToProfile(t *testing.T) {
	cases := []struct {
		name    string
		runtime string
		present bool
		want    string
	}{
		{name: "firecracker sends standard", runtime: miosa.RuntimeFirecracker, present: true, want: "standard"},
		{name: "soma sends soma", runtime: miosa.RuntimeSOMA, present: true, want: "soma"},
		{name: "auto sends auto", runtime: miosa.RuntimeAuto, present: true, want: "auto"},
		{name: "empty runtime omits the key", runtime: "", present: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var body map[string]interface{}
			mux := http.NewServeMux()
			mux.HandleFunc("/sandboxes", func(w http.ResponseWriter, r *http.Request) {
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Fatalf("decode request: %v", err)
				}
				writeJSON(w, http.StatusCreated, map[string]interface{}{
					"data": map[string]interface{}{"id": "sbx_rt", "template_id": miosa.SandboxTemplate},
				})
			})

			client := newTestClient(t, mux)
			if _, err := client.Sandboxes.Create(context.Background(), miosa.CreateSandboxInput{Runtime: tc.runtime}); err != nil {
				t.Fatalf("create: %v", err)
			}

			got, present := body["runtime_profile"]
			if present != tc.present {
				t.Fatalf("runtime_profile present = %v, want %v (body %#v)", present, tc.present, body)
			}
			if tc.present && got != tc.want {
				t.Fatalf("runtime_profile = %#v, want %q", got, tc.want)
			}
		})
	}
}
