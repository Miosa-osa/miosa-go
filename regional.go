package miosa

import (
	"strings"
	"sync"
)

const (
	// ControlPlaneOrigin is the shared MIOSA control-plane origin for all regions.
	ControlPlaneOrigin = "https://api.miosa.ai"
	// DefaultDirectRegion is the default public regional entry point used when an
	// ephemeral direct sandbox create omits Region.
	DefaultDirectRegion = "us-east"
)

// RegionalEndpointInfo describes one canonical MIOSA compute region and its
// HTTPS entry point.
type RegionalEndpointInfo struct {
	ID              string `json:"id"`
	Name            string `json:"name"`
	Location        string `json:"location"`
	Endpoint        string `json:"endpoint"`
	ControlPlaneURL string `json:"control_plane_url"`
	DirectSupported bool   `json:"direct_supported"`
}

// RegionalEndpoints maps canonical MIOSA region IDs to their HTTPS entry points.
var RegionalEndpoints = map[string]RegionalEndpointInfo{
	"us-east": {
		ID:              "us-east",
		Name:            "US-East (New York)",
		Location:        "New York / New Jersey",
		Endpoint:        "https://run-us-east.miosa.ai",
		ControlPlaneURL: ControlPlaneOrigin,
		DirectSupported: true,
	},
	"us-west": {
		ID:              "us-west",
		Name:            "US-West (Los Angeles)",
		Location:        "Los Angeles",
		Endpoint:        "https://run-us-west.miosa.ai",
		ControlPlaneURL: ControlPlaneOrigin,
		DirectSupported: true,
	},
	"us-mia": {
		ID:              "us-mia",
		Name:            "US-East (Miami)",
		Location:        "Miami",
		Endpoint:        "https://run-us-mia.miosa.ai",
		ControlPlaneURL: ControlPlaneOrigin,
		DirectSupported: true,
	},
	"us-east-va": {
		ID:              "us-east-va",
		Name:            "US-East (Virginia)",
		Location:        "Virginia",
		Endpoint:        ControlPlaneOrigin,
		ControlPlaneURL: ControlPlaneOrigin,
		DirectSupported: false,
	},
}

// SupportsDirectRegion reports whether region exposes a direct 1-hop regional
// HTTPS entry point for ephemeral sandboxes.
func SupportsDirectRegion(region string) bool {
	r := strings.TrimSpace(region)
	if r == "" {
		return false
	}
	if r == "us" {
		return true
	}
	info, ok := RegionalEndpoints[r]
	return ok && info.DirectSupported
}

// RegionalEndpoint returns the primary HTTPS entry point for region, falling
// back to ControlPlaneOrigin when region is empty or private-fleet only.
func RegionalEndpoint(region string) string {
	r := strings.TrimSpace(region)
	if r == "" {
		return ControlPlaneOrigin
	}
	if r == "us" {
		return "https://run-us.miosa.ai"
	}
	if info, ok := RegionalEndpoints[r]; ok && info.Endpoint != "" {
		return info.Endpoint
	}
	return ControlPlaneOrigin
}

func directAPIBaseURL(origin string) string {
	trimmed := strings.TrimRight(strings.TrimSpace(origin), "/")
	if trimmed == "" {
		return ""
	}
	if strings.HasSuffix(trimmed, "/api/v1") {
		return trimmed
	}
	return trimmed + "/api/v1"
}

type directHostRegistry struct {
	mu    sync.RWMutex
	hosts map[string]string
}

func newDirectHostRegistry() *directHostRegistry {
	return &directHostRegistry{hosts: make(map[string]string)}
}

func (r *directHostRegistry) set(sandboxID, hostBaseURL string) {
	if r == nil || sandboxID == "" || hostBaseURL == "" {
		return
	}
	r.mu.Lock()
	r.hosts[sandboxID] = hostBaseURL
	r.mu.Unlock()
}

func (r *directHostRegistry) get(sandboxID string) (string, bool) {
	if r == nil || sandboxID == "" {
		return "", false
	}
	r.mu.RLock()
	host, ok := r.hosts[sandboxID]
	r.mu.RUnlock()
	return host, ok
}

func (r *directHostRegistry) delete(sandboxID string) {
	if r == nil || sandboxID == "" {
		return
	}
	r.mu.Lock()
	delete(r.hosts, sandboxID)
	r.mu.Unlock()
}
