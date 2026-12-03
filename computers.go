package miosa

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// ComputerVisibility controls who can access a computer's preview URLs.
type ComputerVisibility string

const (
	VisibilityPublic ComputerVisibility = "public"
	VisibilityTenant ComputerVisibility = "tenant"
	VisibilityKey    ComputerVisibility = "key"
)

// ComputersService provides CRUD operations on computers.
type ComputersService struct {
	client *Client
}

func mergeComputerSettings(settings map[string]any, branding *DesktopBranding, autoWake *bool) map[string]any {
	if branding == nil && autoWake == nil {
		return settings
	}
	out := map[string]any{}
	for k, v := range settings {
		out[k] = v
	}
	if branding != nil {
		out["desktop_branding"] = branding
	}
	if autoWake != nil {
		out["auto_wake"] = *autoWake
	}
	return out
}

func normalizeComputerImageInput(input UpdateComputerImageInput) map[string]string {
	out := map[string]string{}
	tpl := input.TemplateID
	if tpl == "" {
		tpl = input.Image
	}
	if tpl != "" {
		out["template_id"] = tpl
	}
	if input.SandboxTemplateID != "" {
		out["sandbox_template_id"] = input.SandboxTemplateID
	}
	return out
}

// Create provisions a new computer and returns the full resource.
func (s *ComputersService) Create(ctx context.Context, input CreateComputerInput) (*Computer, error) {
	if input.SetupFile != "" {
		if err := ValidateSetupFile(input.SetupFile); err != nil {
			return nil, err
		}
	}
	input.Settings = mergeComputerSettings(input.Settings, input.Branding, input.AutoWake)
	if input.Size == SizeCustom {
		input.Size = ""
	}
	var data ComputerData
	if err := s.client.postJSON(ctx, "/computers", input, &data); err != nil {
		return nil, err
	}
	return s.wrap(data), nil
}

// Update patches a computer's mutable fields, including write-only env merge-patch.
func (s *ComputersService) Update(ctx context.Context, id string, input UpdateComputerInput) (*Computer, error) {
	input.Settings = mergeComputerSettings(input.Settings, input.Branding, input.AutoWake)
	var data ComputerData
	if err := s.client.patchJSON(ctx, "/computers/"+id, input, &data); err != nil {
		return nil, err
	}
	return s.wrap(data), nil
}

// PatchEnv applies a write-only merge-patch to a computer's environment variables.
func (s *ComputersService) PatchEnv(ctx context.Context, id string, env EnvPatch) (*Computer, error) {
	return s.Update(ctx, id, UpdateComputerInput{Env: env})
}

// UpdateImage updates a SOMA computer's backing image in place (POST /computers/:id/image),
// preserving computer ID, viewer URL, and /opt/user persistent disk.
func (s *ComputersService) UpdateImage(ctx context.Context, id string, input UpdateComputerImageInput) (*Computer, error) {
	var data ComputerData
	if err := s.client.postJSON(ctx, fmt.Sprintf("/computers/%s/image", url.PathEscape(id)), normalizeComputerImageInput(input), &data); err != nil {
		return nil, err
	}
	return s.wrap(data), nil
}

// Clone clones an existing computer by ID (POST /computers/:id/clone).
func (s *ComputersService) Clone(ctx context.Context, id string, opts map[string]interface{}) (*Computer, error) {
	if opts == nil {
		opts = map[string]interface{}{}
	}
	var raw json.RawMessage
	path := fmt.Sprintf("/computers/%s/clone", url.PathEscape(id))
	if err := s.client.postJSON(ctx, path, opts, &raw); err != nil {
		return nil, err
	}
	var wrapper struct {
		Data ComputerData `json:"data"`
	}
	if err := json.Unmarshal(raw, &wrapper); err == nil && wrapper.Data.ID != "" {
		return s.wrap(wrapper.Data), nil
	}
	var data ComputerData
	if err := json.Unmarshal(raw, &data); err != nil {
		return nil, err
	}
	return s.wrap(data), nil
}

// Fork spawns 1..16 independent COW forks of a running SOMA computer (POST /computers/:id/fork).
func (s *ComputersService) Fork(ctx context.Context, id string, input ForkComputerInput) (*ForkComputerResult, error) {
	if input.Count != 0 && (input.Count < 1 || input.Count > 16) {
		return nil, fmt.Errorf("count must be between 1 and 16, got %d", input.Count)
	}
	var out ForkComputerResult
	if err := s.client.postJSON(ctx, fmt.Sprintf("/computers/%s/fork", url.PathEscape(id)), input, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// PatchComputerEnv applies a write-only env merge-patch to a computer.
func (c *Client) PatchComputerEnv(ctx context.Context, id string, env EnvPatch) (*Computer, error) {
	return c.Computers.PatchEnv(ctx, id, env)
}

// UpdateComputerImage updates a SOMA computer's backing image in place.
func (c *Client) UpdateComputerImage(ctx context.Context, id string, input UpdateComputerImageInput) (*Computer, error) {
	return c.Computers.UpdateImage(ctx, id, input)
}

// ReapplyBranding reapplies white-label branding to a running computer desktop.
func (s *ComputersService) ReapplyBranding(ctx context.Context, id string) (*ReapplyBrandingResult, error) {
	var out ReapplyBrandingResult
	if err := s.client.postJSON(ctx, fmt.Sprintf("/computers/%s/desktop/branding/reapply", id), map[string]any{}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// List returns a paginated list of computers.
// Pass a zero-value ListComputersInput to use API defaults.
func (s *ComputersService) List(ctx context.Context, input ListComputersInput) (*ComputerListResponse, error) {
	params := map[string]string{}
	if input.Page > 0 {
		params["page"] = strconv.Itoa(input.Page)
	}
	if input.PerPage > 0 {
		params["per_page"] = strconv.Itoa(input.PerPage)
	}
	if input.Status != "" {
		params["status"] = string(input.Status)
	}
	var out ComputerListResponse
	if err := s.client.getJSON(ctx, "/computers"+buildQuery(params), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Get fetches a single computer by ID.
func (s *ComputersService) Get(ctx context.Context, id string) (*Computer, error) {
	var data ComputerData
	if err := s.client.getJSON(ctx, "/computers/"+id, &data); err != nil {
		return nil, err
	}
	return s.wrap(data), nil
}

// Delete permanently destroys a computer.
func (s *ComputersService) Delete(ctx context.Context, id string) error {
	return s.client.deleteJSON(ctx, "/computers/"+id, nil)
}

// wrap creates a Computer from raw data, wiring up all sub-services.
func (s *ComputersService) wrap(data ComputerData) *Computer {
	c := &Computer{
		ComputerData: data,
		client:       s.client,
	}
	c.Files = &FilesService{client: s.client, computerID: data.ID}
	c.Exec = &ExecService{client: s.client, computerID: data.ID}
	c.Snapshots = &SnapshotsService{client: s.client, computerID: data.ID}
	c.Services = &ServicesService{client: s.client, computerID: data.ID}
	c.Domains = &CustomDomainsService{client: s.client, computerID: data.ID}
	c.Events = &EventsService{client: s.client, computerID: data.ID}
	c.NetworkPolicy = &NetworkPolicyService{client: s.client, computerID: data.ID}
	// Extended sub-services.
	c.Terminal = &ComputerTerminalService{client: s.client, computerID: data.ID}
	c.Osa = &ComputerOsaService{client: s.client, computerID: data.ID}
	c.AutoStop = &ComputerAutoStopService{client: s.client, computerID: data.ID}
	c.Inbox = &ComputerInboxService{client: s.client, computerID: data.ID}
	c.Env = &ComputerEnvService{client: s.client, computerID: data.ID}
	c.Logs = &ComputerLogsService{client: s.client, computerID: data.ID}
	c.Metrics = &ComputerMetricsService{client: s.client, computerID: data.ID}
	c.Ports = &ComputerPortsService{client: s.client, computerID: data.ID}
	c.Volumes = &ComputerVolumesService{client: s.client, computerID: data.ID}
	c.Secrets = newSandboxSecretsBinding(s.client, data.ID, "computer")
	c.Network = newSandboxNetworkBinding(s.client, data.ID, "computer")
	c.Audit = newSandboxAuditBinding(s.client, data.ID, "computer")
	return c
}

// ─── Computer resource ────────────────────────────────────────────────────────

// Computer is a live handle to a specific computer resource.
// It embeds ComputerData and exposes action methods (Start, Stop, Click, …).
// Sub-services are scoped to this computer.
type Computer struct {
	ComputerData

	client        *Client
	Files         *FilesService
	Exec          *ExecService
	Snapshots     *SnapshotsService
	Services      *ServicesService
	Domains       *CustomDomainsService
	Events        *EventsService
	NetworkPolicy *NetworkPolicyService
	// Extended sub-services (computer_extras parity).
	Terminal *ComputerTerminalService
	Osa      *ComputerOsaService
	AutoStop *ComputerAutoStopService
	Inbox    *ComputerInboxService
	Env      *ComputerEnvService
	Logs     *ComputerLogsService
	Metrics  *ComputerMetricsService
	Ports    *ComputerPortsService
	Volumes  *ComputerVolumesService
	// Egress — secrets, network allowlist/policy, and audit log pre-scoped
	// to this computer (resource_type="computer").
	Secrets *SandboxSecretsBinding
	Network *SandboxNetworkBinding
	Audit   *SandboxAuditBinding
}

// slug returns the URL-safe slug, falling back to the raw ID.
func (c *Computer) slug() string {
	if c.Slug != "" {
		return c.Slug
	}
	return c.ID
}

// PreviewURL returns the public HTTPS URL that proxies to port inside the VM.
// path defaults to "/". Anyone with the URL can reach it — no auth required.
//
//	url := computer.PreviewURL(3000, "/")
//	// => https://3000-<slug>.sandbox.<tenant-domain>/
func (c *Computer) PreviewURL(port int, pathSegment string) string {
	if pathSegment == "" || !startsWith(pathSegment, "/") {
		pathSegment = "/" + pathSegment
	}
	return fmt.Sprintf("https://%d-%s.sandbox.%s%s", port, c.slug(), c.previewDomain(), pathSegment)
}

// PublicURL returns the root preview URL for the computer's default app port.
func (c *Computer) PublicURL() string {
	return fmt.Sprintf("https://%s.sandbox.%s", c.slug(), c.previewDomain())
}

func (c *Computer) previewDomain() string {
	if c.PreviewDomain != "" {
		return c.PreviewDomain
	}
	return "miosa.app"
}

func startsWith(s, prefix string) bool {
	return len(s) >= len(prefix) && s[:len(prefix)] == prefix
}

// Refresh fetches the latest state of this computer from the API.
func (c *Computer) Refresh(ctx context.Context) error {
	var data ComputerData
	if err := c.client.getJSON(ctx, "/computers/"+c.ID, &data); err != nil {
		return err
	}
	c.ComputerData = data
	return nil
}

// ─── Lifecycle ────────────────────────────────────────────────────────────────

// Start powers on a stopped computer.
func (c *Computer) Start(ctx context.Context) error {
	return c.client.postJSON(ctx, fmt.Sprintf("/computers/%s/start", c.ID), nil, nil)
}

// Stop gracefully shuts down a running computer.
func (c *Computer) Stop(ctx context.Context) error {
	return c.client.postJSON(ctx, fmt.Sprintf("/computers/%s/stop", c.ID), nil, nil)
}

// Restart reboots a running computer.
func (c *Computer) Restart(ctx context.Context) error {
	return c.client.postJSON(ctx, fmt.Sprintf("/computers/%s/restart", c.ID), nil, nil)
}

// Destroy permanently deletes this computer.
func (c *Computer) Destroy(ctx context.Context) error {
	return c.client.deleteJSON(ctx, "/computers/"+c.ID, nil)
}

// Wait polls until the computer reaches the target status or the context is
// cancelled. It refreshes every pollInterval.
func (c *Computer) Wait(ctx context.Context, target ComputerStatus, pollInterval ...time.Duration) error {
	interval := 2 * time.Second
	if len(pollInterval) > 0 && pollInterval[0] > 0 {
		interval = pollInterval[0]
	}
	for {
		if err := c.Refresh(ctx); err != nil {
			return err
		}
		if c.Status == target {
			return nil
		}
		if c.Status == StatusError || c.Status == StatusDestroyed {
			return fmt.Errorf("computer reached terminal state %q while waiting for %q", c.Status, target)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(interval):
		}
	}
}

// ─── Exec ────────────────────────────────────────────────────────────────────

// Bash runs a shell command on the computer and returns the result.
func (c *Computer) Bash(ctx context.Context, command string, timeoutSecs ...int) (*ExecResult, error) {
	input := ExecInput{Command: command}
	if len(timeoutSecs) > 0 {
		input.Timeout = timeoutSecs[0]
	}
	var out ExecResult
	if err := c.client.postJSON(ctx, fmt.Sprintf("/computers/%s/exec", c.ID), input, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Python runs Python code on the computer and returns the result.
func (c *Computer) Python(ctx context.Context, code string, timeoutSecs ...int) (*ExecResult, error) {
	input := ExecPythonInput{Code: code}
	if len(timeoutSecs) > 0 {
		input.Timeout = timeoutSecs[0]
	}
	var out ExecResult
	if err := c.client.postJSON(ctx, fmt.Sprintf("/computers/%s/exec/python", c.ID), input, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// ─── Single-method endpoints ──────────────────────────────────────────────────

// VncCredentials returns the VNC password / connection info for this computer.
func (c *Computer) VncCredentials(ctx context.Context) (map[string]interface{}, error) {
	var out map[string]interface{}
	if err := c.client.getJSON(ctx, fmt.Sprintf("/computers/%s/vnc-credentials", c.ID), &out); err != nil {
		return nil, err
	}
	return out, nil
}

// Apps lists apps installed inside the computer.
func (c *Computer) Apps(ctx context.Context) ([]interface{}, error) {
	var raw map[string]interface{}
	if err := c.client.getJSON(ctx, fmt.Sprintf("/computers/%s/apps", c.ID), &raw); err != nil {
		// fallback: raw list
		var list []interface{}
		if err2 := c.client.getJSON(ctx, fmt.Sprintf("/computers/%s/apps", c.ID), &list); err2 == nil {
			return list, nil
		}
		return nil, err
	}
	for _, key := range []string{"data", "apps", "items"} {
		if v, ok := raw[key]; ok {
			if list, ok := v.([]interface{}); ok {
				return list, nil
			}
		}
	}
	return []interface{}{}, nil
}

// Urls returns the public preview and exposed URLs for this computer.
func (c *Computer) Urls(ctx context.Context) ([]interface{}, error) {
	var raw map[string]interface{}
	if err := c.client.getJSON(ctx, fmt.Sprintf("/computers/%s/urls", c.ID), &raw); err != nil {
		var list []interface{}
		if err2 := c.client.getJSON(ctx, fmt.Sprintf("/computers/%s/urls", c.ID), &list); err2 == nil {
			return list, nil
		}
		return nil, err
	}
	for _, key := range []string{"data", "urls", "items"} {
		if v, ok := raw[key]; ok {
			if list, ok := v.([]interface{}); ok {
				return list, nil
			}
		}
	}
	return []interface{}{}, nil
}

// StreamToken mints a short-lived token for the pixel-stream protocol.
func (c *Computer) StreamToken(ctx context.Context) (map[string]interface{}, error) {
	var out map[string]interface{}
	if err := c.client.postJSON(ctx, fmt.Sprintf("/computers/%s/stream-token", c.ID), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// Clone clones this computer and returns a new Computer handle.
func (c *Computer) Clone(ctx context.Context, opts map[string]interface{}) (*Computer, error) {
	var wrapper struct {
		Data ComputerData `json:"data"`
	}
	if err := c.client.postJSON(ctx, fmt.Sprintf("/computers/%s/clone", c.ID), opts, &wrapper); err != nil {
		// try unwrapped
		var data ComputerData
		if err2 := c.client.postJSON(ctx, fmt.Sprintf("/computers/%s/clone", c.ID), opts, &data); err2 == nil {
			return c.client.Computers.wrap(data), nil
		}
		return nil, err
	}
	return c.client.Computers.wrap(wrapper.Data), nil
}

// Resize changes the underlying VM CPU/RAM bundle. size is a bundle slug
// (e.g. "small", "large") or use opts for explicit cpu_count / memory_mb.
func (c *Computer) Resize(ctx context.Context, size string, opts map[string]interface{}) (*Computer, error) {
	body := map[string]interface{}{}
	for k, v := range opts {
		body[k] = v
	}
	if size != "" {
		body["size"] = size
	}
	var wrapper struct {
		Data ComputerData `json:"data"`
	}
	if err := c.client.postJSON(ctx, fmt.Sprintf("/computers/%s/resize", c.ID), body, &wrapper); err != nil {
		return nil, err
	}
	if wrapper.Data.ID != "" {
		c.ComputerData = wrapper.Data
	}
	return c, nil
}

// Move relocates this computer to a different host or region.
func (c *Computer) Move(ctx context.Context, opts map[string]interface{}) (*Computer, error) {
	var wrapper struct {
		Data ComputerData `json:"data"`
	}
	if err := c.client.postJSON(ctx, fmt.Sprintf("/computers/%s/move", c.ID), opts, &wrapper); err != nil {
		return nil, err
	}
	if wrapper.Data.ID != "" {
		c.ComputerData = wrapper.Data
	}
	return c, nil
}

// UpdateImage updates this SOMA computer's backing image in place (POST /computers/:id/image).
func (c *Computer) UpdateImage(ctx context.Context, input UpdateComputerImageInput) (*Computer, error) {
	var data ComputerData
	if err := c.client.postJSON(ctx, fmt.Sprintf("/computers/%s/image", url.PathEscape(c.ID)), normalizeComputerImageInput(input), &data); err != nil {
		return nil, err
	}
	c.ComputerData = data
	return c, nil
}

// PatchEnv applies a write-only merge-patch to this computer's env vars (PATCH /computers/:id).
func (c *Computer) PatchEnv(ctx context.Context, env EnvPatch) (*Computer, error) {
	var data ComputerData
	if err := c.client.patchJSON(ctx, "/computers/"+url.PathEscape(c.ID), UpdateComputerInput{Env: env}, &data); err != nil {
		return nil, err
	}
	c.ComputerData = data
	return c, nil
}

// Fork spawns 1..16 independent COW forks of this SOMA computer (POST /computers/:id/fork).
func (c *Computer) Fork(ctx context.Context, input ForkComputerInput) (*ForkComputerResult, error) {
	return (&ComputersService{client: c.client}).Fork(ctx, c.ID, input)
}

// ScreenshotRegion captures a desktop region and returns PNG bytes
// (POST /computers/:id/desktop/screenshot/region with a JSON body).
func (c *Computer) ScreenshotRegion(ctx context.Context, x, y, width, height int) ([]byte, error) {
	return c.ScreenshotRegionWithOptions(ctx, x, y, width, height, ScreenshotOptions{})
}

// ScreenshotRegionWithOptions captures a desktop region in PNG or JPEG format.
func (c *Computer) ScreenshotRegionWithOptions(ctx context.Context, x, y, width, height int, opts ScreenshotOptions) ([]byte, error) {
	body := map[string]any{"x": x, "y": y, "width": width, "height": height}
	if opts.Format != "" {
		body["format"] = string(opts.Format)
	}
	if opts.Quality > 0 {
		body["quality"] = opts.Quality
	}
	resp, err := c.client.doWithHeaders(ctx, http.MethodPost,
		fmt.Sprintf("/computers/%s/desktop/screenshot/region", url.PathEscape(c.ID)),
		jsonReader(body), nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}
