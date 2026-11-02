package miosa

import "context"

// RuntimesService lists the sandbox runtimes a sandbox can be placed on, with
// the live gate state of each. It is read-only.
type RuntimesService struct {
	client *Client
}

// ─── Types ────────────────────────────────────────────────────────────────────

// SandboxRuntime is one sandbox runtime the platform can place a sandbox on.
// ID is the selector to pass as CreateSandboxInput.Runtime; RuntimeProfile is
// the wire value the API expects.
type SandboxRuntime struct {
	ID             string `json:"id"`
	RuntimeProfile string `json:"runtime_profile"`
	Label          string `json:"label"`
	Description    string `json:"description"`
	// Default marks the runtime every sandbox uses when none is selected.
	Default   bool `json:"default"`
	Available bool `json:"available"`
	// UnavailableReason is nil when the runtime is available, otherwise a
	// machine code such as "GLOBAL_GATE_CLOSED" or "ORG_RESTRICTED".
	UnavailableReason *string                    `json:"unavailable_reason"`
	Capabilities      SandboxRuntimeCapabilities `json:"capabilities"`
}

// SandboxRuntimeCapabilities is what a runtime can do, and the largest shape it
// accepts.
type SandboxRuntimeCapabilities struct {
	Browser       bool                   `json:"browser"`
	NetworkEgress bool                   `json:"network_egress"`
	Persistence   bool                   `json:"persistence"`
	Pause         bool                   `json:"pause"`
	GPU           bool                   `json:"gpu"`
	MaxShape      SandboxRuntimeMaxShape `json:"max_shape"`
}

// SandboxRuntimeMaxShape is the largest CPU count, memory, and disk a runtime
// accepts.
type SandboxRuntimeMaxShape struct {
	CPUCount   int `json:"cpu_count"`
	MemoryMB   int `json:"memory_mb"`
	DiskSizeMB int `json:"disk_size_mb"`
}

// SandboxRuntimeListResponse wraps GET /sandboxes/runtimes.
type SandboxRuntimeListResponse struct {
	Data []SandboxRuntime `json:"data"`
}

// Runtime selectors for CreateSandboxInput.Runtime.
const (
	RuntimeFirecracker = "firecracker"
	RuntimeSOMA        = "soma"
	RuntimeAuto        = "auto"
)

// runtimeProfile maps a runtime selector to the profile the API expects on the
// wire. Firecracker is spelled "standard" there. An empty selector returns ""
// so the field is omitted and the platform applies its default.
func runtimeProfile(selector string) string {
	switch selector {
	case RuntimeFirecracker:
		return "standard"
	case RuntimeSOMA:
		return "soma"
	case RuntimeAuto:
		return "auto"
	default:
		return ""
	}
}

// ─── Methods ──────────────────────────────────────────────────────────────────

// List returns every sandbox runtime with its live gate state. Available is the
// truth for whether a sandbox can start on it, and UnavailableReason is nil
// when it is available.
func (s *RuntimesService) List(ctx context.Context) ([]SandboxRuntime, error) {
	var out SandboxRuntimeListResponse
	if err := s.client.getJSON(ctx, "/sandboxes/runtimes", &out); err != nil {
		return nil, err
	}
	return out.Data, nil
}
