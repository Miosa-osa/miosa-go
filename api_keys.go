package miosa

import (
	"context"
	"encoding/json"
	"net/url"
	"strconv"
)

// ApiKeysService provides list, create, and delete operations for API keys.
// The plaintext token is returned only at create time; the server stores only a hash.
type ApiKeysService struct {
	client *Client
}

// ─── Types ────────────────────────────────────────────────────────────────────

// ApiKeyData is the API representation of an API key (token omitted after creation).
type ApiKeyData struct {
	ID         string   `json:"id"`
	TenantID   string   `json:"tenant_id"`
	Name       string   `json:"name"`
	Prefix     string   `json:"prefix,omitempty"`
	Scopes     []string `json:"scopes,omitempty"`
	ExpiresAt  string   `json:"expires_at,omitempty"`
	LastUsedAt string   `json:"last_used_at,omitempty"`
	CreatedAt  string   `json:"created_at"`

	// Fields the API returns beyond the original set.
	KeyPrefix string `json:"key_prefix,omitempty"`
	LastFour  string `json:"last_four,omitempty"`
	// KeyType is user, platform or tenant; KeyPurpose is api.
	KeyType          string   `json:"key_type,omitempty"`
	KeyPurpose       string   `json:"key_purpose,omitempty"`
	AllowedIPs       []string `json:"allowed_ips,omitempty"`
	ServiceAccountID string   `json:"service_account_id,omitempty"`
	RateLimitRPM     *int     `json:"rate_limit_rpm,omitempty"`
	// Status is active or revoked.
	Status          string `json:"status,omitempty"`
	WorkspaceID     string `json:"workspace_id,omitempty"`
	ReplacesKeyID   string `json:"replaces_key_id,omitempty"`
	ReplacedByKeyID string `json:"replaced_by_key_id,omitempty"`
	RotatedAt       string `json:"rotated_at,omitempty"`
	RevokedAt       string `json:"revoked_at,omitempty"`

	// Display is "<label> msk_u_ab12cd...wxyz", safe to show in a UI.
	Display     string `json:"display,omitempty"`
	Description string `json:"description,omitempty"`
	Label       string `json:"label,omitempty"`
	// Metadata is the free-form object set at creation (up to 20 keys).
	Metadata       map[string]interface{} `json:"metadata,omitempty"`
	ProjectID      string                 `json:"project_id,omitempty"`
	ExternalUserID string                 `json:"external_user_id,omitempty"`
	RateLimitTier  string                 `json:"rate_limit_tier,omitempty"`
	LastUsedIP     string                 `json:"last_used_ip,omitempty"`
	RequestCount   int64                  `json:"request_count,omitempty"`
	// EndUser is the policy and quota a key bound to an end user inherits; only
	// GET /api-keys/:id sends it.
	EndUser *ApiKeyEndUser `json:"end_user,omitempty"`
}

// ApiKeyEndUser is what a key bound to an end user is held to.
type ApiKeyEndUser struct {
	Policy map[string]interface{} `json:"policy,omitempty"`
	Quota  map[string]interface{} `json:"quota,omitempty"`
}

// ApiKeyCreateResult is returned by Create; Token is the one-time plaintext value.
type ApiKeyCreateResult struct {
	ApiKeyData
	Token string `json:"token,omitempty"`
	Key   string `json:"key,omitempty"` // some backends use "key" instead of "token"
}

// ApiKeyListResponse wraps GET /api-keys.
type ApiKeyListResponse struct {
	Data []ApiKeyData `json:"data"`
}

// CreateApiKeyInput is the request body for POST /api-keys.
type CreateApiKeyInput struct {
	Name           string   `json:"name"`
	Scopes         []string `json:"scopes,omitempty"`
	ExpiresAt      string   `json:"expires_at,omitempty"`
	IdempotencyKey string   `json:"-"`

	// ExpiresInDays is the field the API reads for expiry. Prefer it to ExpiresAt.
	ExpiresInDays int `json:"expires_in_days,omitempty"`
	// KeyType is user (default), platform or tenant; platform and tenant keys
	// need an organization owner or admin.
	KeyType string `json:"key_type,omitempty"`
	// WorkspaceID binds the key to one workspace.
	WorkspaceID string `json:"workspace_id,omitempty"`
	// AllowedIPs restricts the key to these addresses or CIDR ranges.
	AllowedIPs []string `json:"allowed_ips,omitempty"`
	// RateLimitRPM is requests per minute for this key.
	RateLimitRPM int `json:"rate_limit_rpm,omitempty"`

	// Preset names a scope set instead of Scopes; giving both is a 422.
	Preset string `json:"preset,omitempty"`
	// Description is free text, 500 characters.
	Description string `json:"description,omitempty"`
	// Label is a display label of up to 32 characters (letters, digits, space,
	// ".", "-", "_"). It is not part of the secret.
	Label string `json:"label,omitempty"`
	// Metadata is up to 20 keys and 4 KB; values are strings, numbers, booleans or null.
	Metadata map[string]interface{} `json:"metadata,omitempty"`
	// TTLSeconds is a lifetime of 60 to 315360000 seconds. Give at most one of
	// ExpiresAt, TTLSeconds and ExpiresInDays.
	TTLSeconds int `json:"ttl_seconds,omitempty"`
	// ProjectID restricts the key to one project; its workspace becomes the
	// key's workspace.
	ProjectID string `json:"project_id,omitempty"`
	// RateLimitTier is low (60/min), standard (600), high (3000) or max (30000).
	// A personal key tops out at standard.
	RateLimitTier string `json:"rate_limit_tier,omitempty"`
	// ExternalUserID binds the key to one of your end users (owner or admin).
	ExternalUserID string `json:"external_user_id,omitempty"`
	// Machine binds the key to one sandbox or computer (owner or admin, session
	// or organization credential).
	Machine *MachineKeyBinding `json:"machine,omitempty"`
}

// MachineKeyBinding limits a key to one machine. Set Lifecycle, Steer or both.
type MachineKeyBinding struct {
	// Kind is "sandbox" or "computer".
	Kind string `json:"kind"`
	ID   string `json:"id"`
	// Lifecycle lets the machine get itself and stop, pause, resume or snapshot.
	Lifecycle bool `json:"lifecycle,omitempty"`
	// Steer lets it queue a prompt for, or stop, its own agent run.
	Steer bool `json:"steer,omitempty"`
}

// ListApiKeysInput holds optional query parameters for GET /api-keys.
type ListApiKeysInput struct {
	Limit  int
	Cursor string
}

// ─── Methods ──────────────────────────────────────────────────────────────────

// List returns API keys for the authenticated tenant.
func (s *ApiKeysService) List(ctx context.Context, input ListApiKeysInput) (*ApiKeyListResponse, error) {
	params := map[string]string{}
	if input.Cursor != "" {
		params["cursor"] = input.Cursor
	}
	var out ApiKeyListResponse
	if err := s.client.getJSON(ctx, "/api-keys"+buildQuery(params), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Create mints a new API key. The Token field in the result is the one-time plaintext;
// store it immediately — it cannot be retrieved again.
func (s *ApiKeysService) Create(ctx context.Context, input CreateApiKeyInput) (*ApiKeyCreateResult, error) {
	var env apiResponse[ApiKeyCreateResult]
	if err := s.client.postJSONIdempotent(ctx, "/api-keys", input, &env, idemKey(input.IdempotencyKey)); err != nil {
		return nil, err
	}
	return &env.Data, nil
}

// Delete revokes an API key by ID.
func (s *ApiKeysService) Delete(ctx context.Context, id string) error {
	return s.client.deleteJSON(ctx, "/api-keys/"+id, nil)
}

// ApiKeyPreset is a named scope set for minting a key by name.
type ApiKeyPreset struct {
	// Name is read-only, ci, agent or cli.
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Scopes      []string `json:"scopes"`
	// Source is "builtin" or "custom" (your organization's own).
	Source string `json:"source,omitempty"`
}

// Presets returns the server's named scope sets (GET /api-keys/presets), so a
// client picks a name instead of keeping its own copy of the scope lists. Use
// a preset's Scopes as CreateApiKeyInput.Scopes.
func (s *ApiKeysService) Presets(ctx context.Context) ([]ApiKeyPreset, error) {
	var env apiResponse[[]ApiKeyPreset]
	if err := s.client.getJSON(ctx, "/api-keys/presets", &env); err != nil {
		return nil, err
	}
	return env.Data, nil
}

// CreateFromPreset mints a key with the scopes of a named preset. The preset
// is looked up with Presets first, so the scope list is always the server's.
func (s *ApiKeysService) CreateFromPreset(ctx context.Context, preset string, input CreateApiKeyInput) (*ApiKeyCreateResult, error) {
	presets, err := s.Presets(ctx)
	if err != nil {
		return nil, err
	}
	for _, p := range presets {
		if p.Name == preset {
			input.Scopes = p.Scopes
			return s.Create(ctx, input)
		}
	}
	return nil, &MiosaError{Message: "unknown API key preset " + preset, Code: "UNKNOWN_PRESET"}
}

// RotateApiKeyResult is the replacement key from a rotation. Key is the
// one-time plaintext.
type RotateApiKeyResult struct {
	ApiKeyData
	Key string `json:"key"`
	// PreviousKeyValidUntil is when the original stops working, set when a grace
	// period kept it alive; empty when it was revoked at once.
	PreviousKeyValidUntil string `json:"previous_key_valid_until,omitempty"`
}

// Rotate atomically replaces an active key and revokes the original. The
// replacement inherits type, scopes, workspace, rate limit, allowed IPs and
// expiry; pass a name to rename it (empty keeps the original's). 409
// API_KEY_ALREADY_ROTATED when the key already has a replacement.
func (s *ApiKeysService) Rotate(ctx context.Context, id, name string) (*RotateApiKeyResult, error) {
	body := map[string]string{}
	if name != "" {
		body["name"] = name
	}
	var env apiResponse[RotateApiKeyResult]
	if err := s.client.postJSON(ctx, "/api-keys/"+id+"/rotate", body, &env); err != nil {
		return nil, err
	}
	return &env.Data, nil
}

// UpdateApiKeyInput edits a key. Only the members set are sent. A key can be
// narrowed but never widened: Scopes (or Preset) must be covered by the key's
// current scopes (403 SCOPE_ESCALATION otherwise); ExpiresAt or TTLSeconds must be
// sooner than the current expiry; WorkspaceID and ProjectID can be set only
// while the key has none (422 ALREADY_RESTRICTED). Extending a key means
// rotating it.
type UpdateApiKeyInput struct {
	Name *string
	// AllowedIPs replaces the allowlist. A nil slice leaves it alone; an empty
	// non-nil slice clears it.
	AllowedIPs  []string
	Description *string
	Label       *string
	// Metadata replaces the metadata object. Nil leaves it alone.
	Metadata      map[string]interface{}
	RateLimitTier *string
	RateLimitRPM  *int
	Scopes        []string
	Preset        *string
	ExpiresAt     *string
	TTLSeconds    *int
	WorkspaceID   *string
	ProjectID     *string
}

// MarshalJSON sends only the members that are set.
func (in UpdateApiKeyInput) MarshalJSON() ([]byte, error) {
	m := map[string]interface{}{}
	if in.Name != nil {
		m["name"] = *in.Name
	}
	if in.AllowedIPs != nil {
		m["allowed_ips"] = in.AllowedIPs
	}
	if in.Description != nil {
		m["description"] = *in.Description
	}
	if in.Label != nil {
		m["label"] = *in.Label
	}
	if in.Metadata != nil {
		m["metadata"] = in.Metadata
	}
	if in.RateLimitTier != nil {
		m["rate_limit_tier"] = *in.RateLimitTier
	}
	if in.RateLimitRPM != nil {
		m["rate_limit_rpm"] = *in.RateLimitRPM
	}
	if in.Scopes != nil {
		m["scopes"] = in.Scopes
	}
	if in.Preset != nil {
		m["preset"] = *in.Preset
	}
	if in.ExpiresAt != nil {
		m["expires_at"] = *in.ExpiresAt
	}
	if in.TTLSeconds != nil {
		m["ttl_seconds"] = *in.TTLSeconds
	}
	if in.WorkspaceID != nil {
		m["workspace_id"] = *in.WorkspaceID
	}
	if in.ProjectID != nil {
		m["project_id"] = *in.ProjectID
	}
	return json.Marshal(m)
}

// Update edits a key (PATCH /api-keys/:id); see UpdateApiKeyInput for what can change.
func (s *ApiKeysService) Update(ctx context.Context, id string, input UpdateApiKeyInput) (*ApiKeyData, error) {
	var env apiResponse[ApiKeyData]
	if err := s.client.patchJSON(ctx, "/api-keys/"+id, input, &env); err != nil {
		return nil, err
	}
	return &env.Data, nil
}

// Get returns one key. A key bound to an end user also carries EndUser, the
// policy and quota it inherits.
func (s *ApiKeysService) Get(ctx context.Context, id string) (*ApiKeyData, error) {
	var env apiResponse[ApiKeyData]
	if err := s.client.getJSON(ctx, "/api-keys/"+url.PathEscape(id), &env); err != nil {
		return nil, err
	}
	return &env.Data, nil
}

// ApiKeyEventsOptions filter a key's audit events.
type ApiKeyEventsOptions struct {
	// Limit is at most 200.
	Limit int
	// Type is an action prefix such as "api_key.rotated".
	Type string
}

// Events returns the key's audit events, newest first: created, updated,
// rotated, revoked, rotation_completed and auth_failed (with the reason).
func (s *ApiKeysService) Events(ctx context.Context, id string, opts ApiKeyEventsOptions) ([]AuditEntry, error) {
	q := map[string]string{"type": opts.Type}
	if opts.Limit > 0 {
		q["limit"] = strconv.Itoa(opts.Limit)
	}
	var env apiResponse[[]AuditEntry]
	if err := s.client.getJSON(ctx, "/api-keys/"+url.PathEscape(id)+"/events"+buildQuery(q), &env); err != nil {
		return nil, err
	}
	return env.Data, nil
}

// RotateInput configures RotateWith.
type RotateInput struct {
	// Name renames the replacement; empty keeps the original's.
	Name string `json:"name,omitempty"`
	// GracePeriodSeconds keeps the original valid for a while (0 to 604800, so
	// at most 7 days). Zero revokes it at once. A SOMA runner may serve the
	// original up to 30 seconds past the cutoff.
	GracePeriodSeconds int `json:"grace_period_seconds,omitempty"`
}

// RotateWith rotates a key, optionally with an overlap. The result carries
// PreviousKeyValidUntil when a grace period was given. A rotated key cannot be
// rotated again (409 API_KEY_ALREADY_ROTATED).
func (s *ApiKeysService) RotateWith(ctx context.Context, id string, in RotateInput) (*RotateApiKeyResult, error) {
	var env apiResponse[RotateApiKeyResult]
	if err := s.client.postJSON(ctx, "/api-keys/"+url.PathEscape(id)+"/rotate", in, &env); err != nil {
		return nil, err
	}
	return &env.Data, nil
}

// CreatePresetInput defines an organization preset.
type CreatePresetInput struct {
	// Name is lower-case letters, digits, "-" and "_" (48 characters at most).
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	Scopes      []string `json:"scopes"`
}

// CreatePreset saves a custom preset (owner or admin). 409 when the name is
// taken or is a built-in; 429 past 50 presets. Mint from it with
// CreateApiKeyInput.Preset.
func (s *ApiKeysService) CreatePreset(ctx context.Context, in CreatePresetInput) (*ApiKeyPreset, error) {
	var env apiResponse[ApiKeyPreset]
	if err := s.client.postJSON(ctx, "/api-keys/presets", in, &env); err != nil {
		return nil, err
	}
	return &env.Data, nil
}

// DeletePreset removes a custom preset (owner or admin). Built-ins are 409.
// Keys already minted from it are unchanged.
func (s *ApiKeysService) DeletePreset(ctx context.Context, name string) error {
	return s.client.deleteJSON(ctx, "/api-keys/presets/"+url.PathEscape(name), nil)
}

// Rate-limit tiers for CreateApiKeyInput.RateLimitTier.
const (
	RateTierLow      = "low"      // 60 requests per minute
	RateTierStandard = "standard" // 600
	RateTierHigh     = "high"     // 3000
	RateTierMax      = "max"      // 30000
)

// Error codes the API-key routes return, for IsCode.
const (
	CodeScopeEscalation      = "SCOPE_ESCALATION"
	CodeScopeCeilingExceeded = "SCOPE_CEILING_EXCEEDED"
	CodeAPIKeyAlreadyRotated = "API_KEY_ALREADY_ROTATED"
	CodeAPIKeyIPNotAllowed   = "API_KEY_IP_NOT_ALLOWED"
	CodeAPIKeyProjectForbid  = "API_KEY_PROJECT_FORBIDDEN"
	CodeAPIKeyRateLimited    = "API_KEY_RATE_LIMITED"
	CodeAlreadyRestricted    = "ALREADY_RESTRICTED"
	CodeUnknownPreset        = "UNKNOWN_PRESET"
	CodePresetBuiltin        = "PRESET_BUILTIN"
	CodePresetNameReserved   = "PRESET_NAME_RESERVED"
)
