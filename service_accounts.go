package miosa

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
)

// ServiceAccount is a non-human principal that owns scope-limited API keys.
type ServiceAccount struct {
	// ScopeCeiling is the most any key of the account can hold; nil means none.
	ScopeCeiling    []string `json:"scope_ceiling,omitempty"`
	ID              string   `json:"id"`
	Name            string   `json:"name"`
	Description     string   `json:"description,omitempty"`
	CreatedByUserID string   `json:"created_by_user_id,omitempty"`
	CreatedAt       string   `json:"created_at,omitempty"`
	UpdatedAt       string   `json:"updated_at,omitempty"`
}

// CreateServiceAccountInput is the body of creating a service account.
type CreateServiceAccountInput struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	// ScopeCeiling caps the scopes of every key the account owns (wildcards
	// allowed). A key above it is 422 SCOPE_CEILING_EXCEEDED.
	ScopeCeiling []string `json:"scope_ceiling,omitempty"`
}

// UpdateServiceAccountInput changes a service account. Nil members are left alone.
type UpdateServiceAccountInput struct {
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
	// ScopeCeiling sets the ceiling. Lowering it narrows the account's existing
	// keys in the same transaction; a key left with no scope is revoked.
	ScopeCeiling []string `json:"scope_ceiling,omitempty"`
	// ClearScopeCeiling removes the ceiling (sends null).
	ClearScopeCeiling bool `json:"-"`
}

// MarshalJSON sends scope_ceiling as null when ClearScopeCeiling is set.
func (in UpdateServiceAccountInput) MarshalJSON() ([]byte, error) {
	m := map[string]interface{}{}
	if in.Name != nil {
		m["name"] = *in.Name
	}
	if in.Description != nil {
		m["description"] = *in.Description
	}
	switch {
	case in.ClearScopeCeiling:
		m["scope_ceiling"] = nil
	case in.ScopeCeiling != nil:
		m["scope_ceiling"] = in.ScopeCeiling
	}
	return json.Marshal(m)
}

// ServiceAccountKeyInput mints a key owned by a service account.
type ServiceAccountKeyInput struct {
	Name string `json:"name,omitempty"`
	// Scopes is required: a non-empty list of valid scopes.
	Scopes []string `json:"scopes,omitempty"`
	// AllowedIPs restricts the key to these addresses or CIDR ranges.
	AllowedIPs []string `json:"allowed_ips,omitempty"`
	// WorkspaceID binds the key to one workspace of the organization.
	WorkspaceID string `json:"workspace_id,omitempty"`
	// ExpiresInDays sets an expiry; zero means the key does not expire.
	ExpiresInDays int `json:"expires_in_days,omitempty"`

	// Preset names a scope set; the server requires Scopes or Preset.
	Preset string `json:"preset,omitempty"`
	// Description, Label, Metadata, TTLSeconds, ProjectID and RateLimitTier work
	// as on CreateApiKeyInput. Tiers up to "max" are allowed here.
	Description   string                 `json:"description,omitempty"`
	Label         string                 `json:"label,omitempty"`
	Metadata      map[string]interface{} `json:"metadata,omitempty"`
	TTLSeconds    int                    `json:"ttl_seconds,omitempty"`
	ProjectID     string                 `json:"project_id,omitempty"`
	RateLimitTier string                 `json:"rate_limit_tier,omitempty"`
}

// ServiceAccountKey is a key owned by a service account. Key is the one-time
// plaintext, set only on the create response.
type ServiceAccountKey struct {
	ApiKeyData
	Key string `json:"key,omitempty"`
}

// DeletedServiceAccount is the result of deleting a service account.
type DeletedServiceAccount struct {
	ID          string `json:"id"`
	Deleted     bool   `json:"deleted"`
	RevokedKeys int    `json:"revoked_keys"`
}

// ServiceAccountsService manages service accounts. Owners and admins only.
// Accessed via Client.ServiceAccounts. Keys minted here are rotated,
// restricted and revoked through ApiKeysService.
type ServiceAccountsService struct {
	client *Client
}

// List returns the organization's service accounts.
func (s *ServiceAccountsService) List(ctx context.Context) ([]ServiceAccount, error) {
	var out apiResponse[[]ServiceAccount]
	if err := s.client.getJSON(ctx, "/service-accounts", &out); err != nil {
		return nil, err
	}
	return out.Data, nil
}

// Create makes a service account. 429 SERVICE_ACCOUNT_LIMIT at the cap.
func (s *ServiceAccountsService) Create(ctx context.Context, in CreateServiceAccountInput) (*ServiceAccount, error) {
	if in.Name == "" {
		return nil, errors.New("name is required")
	}
	var out apiResponse[ServiceAccount]
	if err := s.client.postJSON(ctx, "/service-accounts", in, &out); err != nil {
		return nil, err
	}
	return &out.Data, nil
}

// Update changes a service account's name or description.
func (s *ServiceAccountsService) Update(ctx context.Context, id string, in UpdateServiceAccountInput) (*ServiceAccount, error) {
	var out apiResponse[ServiceAccount]
	if err := s.client.patchJSON(ctx, "/service-accounts/"+url.PathEscape(id), in, &out); err != nil {
		return nil, err
	}
	return &out.Data, nil
}

// Delete deletes a service account and revokes every key it owns.
func (s *ServiceAccountsService) Delete(ctx context.Context, id string) (*DeletedServiceAccount, error) {
	var out apiResponse[DeletedServiceAccount]
	if err := s.client.deleteJSON(ctx, "/service-accounts/"+url.PathEscape(id), &out); err != nil {
		return nil, err
	}
	return &out.Data, nil
}

// Keys lists the keys a service account owns.
func (s *ServiceAccountsService) Keys(ctx context.Context, id string) ([]ApiKeyData, error) {
	var out apiResponse[[]ApiKeyData]
	if err := s.client.getJSON(ctx, "/service-accounts/"+url.PathEscape(id)+"/keys", &out); err != nil {
		return nil, err
	}
	return out.Data, nil
}

// CreateKey mints a key owned by the service account. The plaintext Key is
// returned once.
func (s *ServiceAccountsService) CreateKey(ctx context.Context, id string, in ServiceAccountKeyInput) (*ServiceAccountKey, error) {
	if len(in.Scopes) == 0 && in.Preset == "" {
		return nil, errors.New("scopes (or preset) must be given")
	}
	var out apiResponse[ServiceAccountKey]
	if err := s.client.postJSON(ctx, "/service-accounts/"+url.PathEscape(id)+"/keys", in, &out); err != nil {
		return nil, err
	}
	return &out.Data, nil
}
