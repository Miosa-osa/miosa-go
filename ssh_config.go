package miosa

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
)

// Wire contract: miosa-compute docs/api/ssh.md (PRs #1798 and #1803).
//
// An organization controls how SSH works for its own users: the login account,
// the principal in certificates, lifetimes, extensions, its own certificate
// authority, a white-label tunnel hostname, and keys that stay authorized.
// Everything is opt-in; with no configuration SSH behaves as it always has.
// Scopes: ssh:read to read, ssh:write to change.

// AbsoluteMaxSSHCertificateTTLSeconds is the longest certificate lifetime the
// API ever signs, whatever the organization setting (12 hours).
const AbsoluteMaxSSHCertificateTTLSeconds = 43200

// Error codes the SSH routes return, for IsCode.
const (
	CodeSSHDisabled         = "SSH_DISABLED"
	CodeInvalidSSHSetting   = "INVALID_SSH_SETTING"
	CodeCAAlreadyRegistered = "CA_ALREADY_REGISTERED"
	CodeNoActiveCA          = "NO_ACTIVE_CA"
	CodeInvalidCAKey        = "INVALID_CA_KEY"
	CodeInvalidOverlap      = "INVALID_OVERLAP"
	CodeKeyTypeNotAllowed   = "KEY_TYPE_NOT_ALLOWED"
	CodeInvalidTTL          = "INVALID_TTL"
	CodeHostnameTaken       = "HOSTNAME_TAKEN"
	CodeReservedHostname    = "RESERVED_HOSTNAME"
	CodeInvalidHostname     = "INVALID_HOSTNAME"
	CodeInvalidPublicKey    = "INVALID_PUBLIC_KEY"
	CodeTooManyKeys         = "TOO_MANY_KEYS"
	CodeSSHKeyInstallFailed = "SSH_KEY_INSTALL_FAILED"
)

// SSHService is reached as client.SSH.
type SSHService struct{ client *Client }

// ─── Settings ────────────────────────────────────────────────────────────────

// SSHScope names the level a setting applies to. A machine uses its own value,
// else its environment's, else its workspace's, else the organization's.
type SSHScope struct{ path string }

// SSHOrganization is the organization-wide level.
func SSHOrganization() SSHScope { return SSHScope{"/ssh/settings"} }

// SSHWorkspace is one workspace.
func SSHWorkspace(id string) SSHScope {
	return SSHScope{"/workspaces/" + url.PathEscape(id) + "/ssh-settings"}
}

// SSHEnvironment is every machine built from an environment.
func SSHEnvironment(id string) SSHScope {
	return SSHScope{"/environments/" + url.PathEscape(id) + "/ssh-settings"}
}

// SSHSandbox is one machine.
func SSHSandbox(id string) SSHScope {
	return SSHScope{"/sandboxes/" + url.PathEscape(id) + "/ssh-settings"}
}

// SSHSettingValues are the settings at one level. In Overrides a nil member
// inherits; in Effective every member is set.
type SSHSettingValues struct {
	Enabled           *bool             `json:"enabled"`
	LoginUser         *string           `json:"login_user"`
	Sudo              *bool             `json:"sudo"`
	PrincipalFormat   *string           `json:"principal_format"`
	DefaultTTLSeconds *int              `json:"default_ttl_seconds"`
	MaxTTLSeconds     *int              `json:"max_ttl_seconds"`
	Extensions        []string          `json:"extensions"`
	CriticalOptions   map[string]string `json:"critical_options"`
	AllowedKeyTypes   []string          `json:"allowed_key_types"`
}

// SSHLimits are the platform bounds for the settings.
type SSHLimits struct {
	MaxTTLSeconds int      `json:"max_ttl_seconds"`
	Extensions    []string `json:"extensions"`
	KeyTypes      []string `json:"key_types"`
}

// SSHSettingsView is what GET returns for one level.
type SSHSettingsView struct {
	Scope struct {
		Type string `json:"type"`
		ID   string `json:"id,omitempty"`
	} `json:"scope"`
	// Overrides is what is set at this level.
	Overrides SSHSettingValues `json:"overrides"`
	// Effective is what applies once inheritance is resolved.
	Effective SSHSettingValues `json:"effective"`
	Limits    SSHLimits        `json:"limits"`
}

// SSHSettingsInput changes settings. Only the members set are sent, and a PUT
// changes only those. Inherit names members to send as null, which goes back to
// inheriting them (for example "login_user").
type SSHSettingsInput struct {
	Enabled           *bool
	LoginUser         *string
	Sudo              *bool
	PrincipalFormat   *string
	DefaultTTLSeconds *int
	MaxTTLSeconds     *int
	Extensions        []string
	CriticalOptions   map[string]string
	AllowedKeyTypes   []string
	Inherit           []string
}

// MarshalJSON sends the members that are set, and null for each name in Inherit.
func (in SSHSettingsInput) MarshalJSON() ([]byte, error) {
	m := map[string]interface{}{}
	if in.Enabled != nil {
		m["enabled"] = *in.Enabled
	}
	if in.LoginUser != nil {
		m["login_user"] = *in.LoginUser
	}
	if in.Sudo != nil {
		m["sudo"] = *in.Sudo
	}
	if in.PrincipalFormat != nil {
		m["principal_format"] = *in.PrincipalFormat
	}
	if in.DefaultTTLSeconds != nil {
		m["default_ttl_seconds"] = *in.DefaultTTLSeconds
	}
	if in.MaxTTLSeconds != nil {
		m["max_ttl_seconds"] = *in.MaxTTLSeconds
	}
	if in.Extensions != nil {
		m["extensions"] = in.Extensions
	}
	if in.CriticalOptions != nil {
		m["critical_options"] = in.CriticalOptions
	}
	if in.AllowedKeyTypes != nil {
		m["allowed_key_types"] = in.AllowedKeyTypes
	}
	for _, name := range in.Inherit {
		m[name] = nil
	}
	return json.Marshal(m)
}

// Settings reads the settings at a level.
func (s *SSHService) Settings(ctx context.Context, scope SSHScope) (*SSHSettingsView, error) {
	var out apiResponse[SSHSettingsView]
	if err := s.client.getJSON(ctx, scope.path, &out); err != nil {
		return nil, err
	}
	return &out.Data, nil
}

// SetSettings changes settings at a level (422 INVALID_SSH_SETTING names the
// field). Turning SSH off with Enabled=false makes certificates, ssh-keys,
// authorized-keys, ssh-info and the tunnel answer 403 SSH_DISABLED; a more
// specific level can turn it back on.
func (s *SSHService) SetSettings(ctx context.Context, scope SSHScope, in SSHSettingsInput) (*SSHSettingsView, error) {
	var out apiResponse[SSHSettingsView]
	if err := s.client.putJSON(ctx, scope.path, in, &out); err != nil {
		return nil, err
	}
	return &out.Data, nil
}

// ResetSettings removes every override at a workspace, environment or machine
// level, so it inherits again. The organization level cannot be deleted; use
// SetSettings with Inherit.
func (s *SSHService) ResetSettings(ctx context.Context, scope SSHScope) error {
	if scope.path == SSHOrganization().path {
		return errors.New("miosa: the organization SSH settings cannot be deleted; use SetSettings with Inherit")
	}
	return s.client.deleteJSON(ctx, scope.path, nil)
}

// ─── Certificate authority ───────────────────────────────────────────────────

// SSHAuthority is one certificate authority of the organization.
type SSHAuthority struct {
	ID          string `json:"id"`
	PublicKey   string `json:"public_key"`
	Fingerprint string `json:"fingerprint"`
	// Status is active, retiring or retired.
	Status string `json:"status"`
	// Source is registered (you brought the key) or generated.
	Source      string `json:"source"`
	RetireAfter string `json:"retire_after,omitempty"`
	InsertedAt  string `json:"inserted_at,omitempty"`
}

// SSHCAStatus is the CA picture for the organization.
type SSHCAStatus struct {
	// Source is "tenant" when your CA signs, "platform" otherwise.
	Source      string         `json:"source"`
	Authorities []SSHAuthority `json:"authorities"`
	// PlatformPublicKey is the MIOSA CA, used when you have none.
	PlatformPublicKey string `json:"platform_public_key"`
	// TrustedByGuests are the keys guests accept: yours, plus any still
	// retiring.
	TrustedByGuests SSHKeyLines `json:"trusted_by_guests"`
}

// SSHKeyLines is a list of authorized_keys lines. The API may send them as one
// newline-separated string or as a list; both decode.
type SSHKeyLines []string

// UnmarshalJSON accepts a string or a list of strings.
func (l *SSHKeyLines) UnmarshalJSON(b []byte) error {
	var list []string
	if err := json.Unmarshal(b, &list); err == nil {
		*l = list
		return nil
	}
	var one string
	if err := json.Unmarshal(b, &one); err != nil {
		return err
	}
	*l = nil
	for _, line := range strings.Split(one, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			*l = append(*l, line)
		}
	}
	return nil
}

// SSHCAInput registers or rotates to a CA. Give PrivateKey (an unencrypted
// OpenSSH ed25519 key, or a base64 32-byte seed) or set Generate.
type SSHCAInput struct {
	PrivateKey string `json:"private_key,omitempty"`
	// Generate makes MIOSA create the key pair; you never hold the private key.
	Generate bool `json:"generate,omitempty"`
	// OverlapMinutes (rotate only, 0 to 10080, default 60) is how long the old
	// CA stays trusted so certificates it issued keep working. Choose at least
	// your longest certificate lifetime.
	OverlapMinutes *int `json:"overlap_minutes,omitempty"`
}

// CA returns the active and retiring authorities and what guests trust.
func (s *SSHService) CA(ctx context.Context) (*SSHCAStatus, error) {
	var out apiResponse[SSHCAStatus]
	if err := s.client.getJSON(ctx, "/ssh/ca", &out); err != nil {
		return nil, err
	}
	return &out.Data, nil
}

// RegisterCA makes your CA sign certificates and guests trust it (409
// CA_ALREADY_REGISTERED if you have one; 422 INVALID_CA_KEY). The private key is
// encrypted, used in memory for one signature at a time, and never returned.
func (s *SSHService) RegisterCA(ctx context.Context, in SSHCAInput) (*SSHAuthority, error) {
	if in.PrivateKey == "" && !in.Generate {
		return nil, errors.New("miosa: give a private key or set Generate")
	}
	in.OverlapMinutes = nil
	var out apiResponse[SSHAuthority]
	if err := s.client.postJSON(ctx, "/ssh/ca", in, &out); err != nil {
		return nil, err
	}
	return &out.Data, nil
}

// RotateCA switches to a new CA; the old one stays trusted for OverlapMinutes.
func (s *SSHService) RotateCA(ctx context.Context, in SSHCAInput) (*SSHAuthority, error) {
	if in.PrivateKey == "" && !in.Generate {
		return nil, errors.New("miosa: give a private key or set Generate")
	}
	var out apiResponse[SSHAuthority]
	if err := s.client.postJSON(ctx, "/ssh/ca/rotate", in, &out); err != nil {
		return nil, err
	}
	return &out.Data, nil
}

// RemoveCA returns to the platform CA. overlapMinutes may be nil for the default.
func (s *SSHService) RemoveCA(ctx context.Context, overlapMinutes *int) error {
	var body interface{}
	if overlapMinutes != nil {
		body = map[string]int{"overlap_minutes": *overlapMinutes}
	}
	return s.client.sendJSON(ctx, http.MethodDelete, "/ssh/ca", body, nil)
}

// ─── White-label tunnel hostname ─────────────────────────────────────────────

// SSHHost is a hostname you want connection details to show.
type SSHHost struct {
	ID                string `json:"id"`
	Hostname          string `json:"hostname"`
	VerificationToken string `json:"verification_token"`
	// Status is pending or verified.
	Status        string `json:"status"`
	VerifiedAt    string `json:"verified_at,omitempty"`
	LastCheckedAt string `json:"last_checked_at,omitempty"`
}

// VerificationRecord is the TXT record that proves you control the name.
func (h SSHHost) VerificationRecord() (name, value string) {
	return "_miosa-ssh-verify." + h.Hostname, h.VerificationToken
}

// Verified reports whether the name is verified.
func (h SSHHost) Verified() bool { return h.Status == "verified" }

// Hosts lists your hostnames and their status.
func (s *SSHService) Hosts(ctx context.Context) ([]SSHHost, error) {
	var out apiResponse[[]SSHHost]
	if err := s.client.getJSON(ctx, "/ssh/hosts", &out); err != nil {
		return nil, err
	}
	return out.Data, nil
}

// AddHost registers a hostname (for example ssh.example.com) and returns the
// TXT record to publish. Names under MIOSA's own domains are refused
// (RESERVED_HOSTNAME); one organization can hold a verified name
// (HOSTNAME_TAKEN); at most 10 per organization. Point the name at the MIOSA
// edge with a CNAME as well.
func (s *SSHService) AddHost(ctx context.Context, hostname string) (*SSHHost, error) {
	if hostname == "" {
		return nil, errors.New("miosa: hostname is required")
	}
	var out apiResponse[SSHHost]
	if err := s.client.postJSON(ctx, "/ssh/hosts", map[string]string{"hostname": hostname}, &out); err != nil {
		return nil, err
	}
	return &out.Data, nil
}

// VerifyHost checks the TXT record. Once verified, the tunnel URL and the
// generated ssh_config use the name; REST calls still go to the API host.
func (s *SSHService) VerifyHost(ctx context.Context, id string) (*SSHHost, error) {
	var out apiResponse[SSHHost]
	if err := s.client.postJSON(ctx, "/ssh/hosts/"+url.PathEscape(id)+"/verify", nil, &out); err != nil {
		return nil, err
	}
	return &out.Data, nil
}

// RemoveHost deletes a hostname.
func (s *SSHService) RemoveHost(ctx context.Context, id string) error {
	return s.client.deleteJSON(ctx, "/ssh/hosts/"+url.PathEscape(id), nil)
}

// ─── Authorized keys: labels, expiry, revoke ─────────────────────────────────

// SSHAuthorizedKey is a key that stays authorized on a machine and can be
// listed and revoked.
type SSHAuthorizedKey struct {
	ID             string `json:"id"`
	SandboxID      string `json:"sandbox_id"`
	Label          string `json:"label,omitempty"`
	PublicKey      string `json:"public_key"`
	Fingerprint    string `json:"fingerprint"`
	LoginUser      string `json:"login_user"`
	ExternalUserID string `json:"external_user_id,omitempty"`
	ExpiresAt      string `json:"expires_at,omitempty"`
	RevokedAt      string `json:"revoked_at,omitempty"`
	LastError      string `json:"last_error,omitempty"`
	// GuestRemoved is false when a revoke could not reach the guest; repeat the
	// revoke to finish. Nil when the response did not say.
	GuestRemoved *bool `json:"guest_removed,omitempty"`
}

// AddAuthorizedKeyInput adds a key to a machine's login user.
type AddAuthorizedKeyInput struct {
	PublicKey string `json:"public_key"`
	// Label is up to 64 characters.
	Label string `json:"label,omitempty"`
	// ExpiresInSeconds (60 to 31622400) or ExpiresAt (ISO 8601): give one. The
	// expiry is written into the key line, so the guest's sshd refuses the key
	// at that instant by itself.
	ExpiresInSeconds int    `json:"expires_in_seconds,omitempty"`
	ExpiresAt        string `json:"expires_at,omitempty"`
	// ExternalUserID records which of your end users the key is for.
	ExternalUserID string `json:"external_user_id,omitempty"`
}

// AuthorizedKeys lists the keys on a machine (scope sandboxes:read).
func (s *SandboxesService) AuthorizedKeys(ctx context.Context, sandboxID string, includeRevoked bool) ([]SSHAuthorizedKey, error) {
	q := map[string]string{}
	if includeRevoked {
		q["include_revoked"] = "true"
	}
	var out apiResponse[[]SSHAuthorizedKey]
	if err := s.client.getJSON(ctx, "/sandboxes/"+url.PathEscape(sandboxID)+"/authorized-keys"+buildQuery(q), &out); err != nil {
		return nil, err
	}
	return out.Data, nil
}

// AddAuthorizedKey adds a key (scope sandboxes:exec). Adding the same key again
// updates it. At most 50 active keys per machine (422 TOO_MANY_KEYS).
func (s *SandboxesService) AddAuthorizedKey(ctx context.Context, sandboxID string, in AddAuthorizedKeyInput) (*SSHAuthorizedKey, error) {
	if in.PublicKey == "" {
		return nil, errors.New("miosa: public_key is required")
	}
	if in.ExpiresInSeconds != 0 && in.ExpiresAt != "" {
		return nil, errors.New("miosa: give ExpiresInSeconds or ExpiresAt, not both")
	}
	var out apiResponse[SSHAuthorizedKey]
	if err := s.client.postJSON(ctx, "/sandboxes/"+url.PathEscape(sandboxID)+"/authorized-keys", in, &out); err != nil {
		return nil, err
	}
	return &out.Data, nil
}

// RevokeAuthorizedKey removes a key from the guest and marks it revoked. When
// the guest cannot be reached the key is still revoked and GuestRemoved is
// false; call again to finish.
func (s *SandboxesService) RevokeAuthorizedKey(ctx context.Context, sandboxID, keyID string) (*SSHAuthorizedKey, error) {
	var out apiResponse[SSHAuthorizedKey]
	path := "/sandboxes/" + url.PathEscape(sandboxID) + "/authorized-keys/" + url.PathEscape(keyID)
	if err := s.client.deleteJSON(ctx, path, &out); err != nil {
		return nil, err
	}
	return &out.Data, nil
}

// EndUserKeys lists every key a user of yours holds across all machines (scope
// ssh:read). A credential bound to an end user sees only its own user.
func (s *SSHService) EndUserKeys(ctx context.Context, externalUserID string) ([]SSHAuthorizedKey, error) {
	var out apiResponse[[]SSHAuthorizedKey]
	if err := s.client.getJSON(ctx, "/ssh/end-users/"+url.PathEscape(externalUserID)+"/keys", &out); err != nil {
		return nil, err
	}
	return out.Data, nil
}

// RevokeEndUserKeys revokes everything that user holds (scope ssh:write) and
// returns the keys it touched.
func (s *SSHService) RevokeEndUserKeys(ctx context.Context, externalUserID string) ([]SSHAuthorizedKey, error) {
	var out apiResponse[[]SSHAuthorizedKey]
	if err := s.client.deleteJSON(ctx, "/ssh/end-users/"+url.PathEscape(externalUserID)+"/keys", &out); err != nil {
		return nil, err
	}
	return out.Data, nil
}
