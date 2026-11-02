package miosa

import (
	"context"
	"errors"
	"net/url"
)

// MaxSSHCertificateTTLSeconds is the longest certificate lifetime the API signs
// by default. An organization can raise its own limit up to
// AbsoluteMaxSSHCertificateTTLSeconds (see SSHService.SetSettings); the API
// refuses a request above the effective limit with 422 INVALID_TTL.
const MaxSSHCertificateTTLSeconds = 3600

// SSHCertificateInput asks for a short-lived SSH certificate for one sandbox.
type SSHCertificateInput struct {
	// PublicKey is the OpenSSH ed25519, ecdsa or rsa public key to sign.
	PublicKey string `json:"public_key"`
	// TTLSeconds is the lifetime, 1 to the organization's limit (3600 unless it
	// raised it, 43200 at most); zero uses the effective default (15 minutes).
	TTLSeconds int `json:"ttl_seconds,omitempty"`
}

// SSHCertificate is a signed, machine-bound SSH certificate. Connect with the
// private key and this certificate through the authenticated tunnel at
// TunnelURL; nothing stays authorized in the sandbox afterwards.
type SSHCertificate struct {
	Certificate string `json:"certificate"`
	// Principal is "sandbox-<id>"; another sandbox's sshd refuses it.
	Principal   string `json:"principal"`
	User        string `json:"user"`
	KeyID       string `json:"key_id"`
	Serial      int64  `json:"serial"`
	ValidAfter  string `json:"valid_after"`
	ValidBefore string `json:"valid_before"`
	TTLSeconds  int    `json:"ttl_seconds"`
	CAPublicKey string `json:"ca_public_key"`
	SandboxID   string `json:"sandbox_id"`
	Transport   string `json:"transport"`
	TunnelURL   string `json:"tunnel_url"`

	// Set when the organization configures SSH (see SSHService).
	Sudo            bool              `json:"sudo,omitempty"`
	Extensions      []string          `json:"extensions,omitempty"`
	CriticalOptions map[string]string `json:"critical_options,omitempty"`
	CAFingerprint   string            `json:"ca_fingerprint,omitempty"`
}

// IssueSSHCertificate signs a short-lived SSH certificate for a running
// sandbox (POST /sandboxes/:id/ssh-certificates, scope sandboxes:exec). The
// sandbox must be running (409 SANDBOX_NOT_RUNNING otherwise).
func (s *SandboxesService) IssueSSHCertificate(ctx context.Context, id string, in SSHCertificateInput) (*SSHCertificate, error) {
	if in.PublicKey == "" {
		return nil, errors.New("public_key is required")
	}
	if in.TTLSeconds < 0 || in.TTLSeconds > AbsoluteMaxSSHCertificateTTLSeconds {
		return nil, errors.New("ttl_seconds must be between 1 and 43200")
	}
	var out apiResponse[SSHCertificate]
	if err := s.client.postJSON(ctx, "/sandboxes/"+url.PathEscape(id)+"/ssh-certificates", in, &out); err != nil {
		return nil, err
	}
	return &out.Data, nil
}

// SSHCertificateInfo says how to get a short-lived certificate for a sandbox.
type SSHCertificateInfo struct {
	// Available is false until the control plane has an SSH CA configured.
	Available bool   `json:"available"`
	Method    string `json:"method"`
	Endpoint  string `json:"endpoint"`
	Principal string `json:"principal"`
	// PrincipalFormat is "sandbox-<sandbox id>".
	PrincipalFormat   string `json:"principal_format"`
	DefaultTTLSeconds int    `json:"default_ttl_seconds"`
	MaxTTLSeconds     int    `json:"max_ttl_seconds"`
	// PrincipalTemplate is the organization's principal_format, for example
	// "sandbox-{sandbox_id}".
	PrincipalTemplate string            `json:"principal_template,omitempty"`
	Extensions        []string          `json:"extensions,omitempty"`
	CriticalOptions   map[string]string `json:"critical_options,omitempty"`
}

// SSHHostKey is the guest's own host key, read from inside the guest.
type SSHHostKey struct {
	Type        string `json:"type"`
	PublicKey   string `json:"public_key"`
	Fingerprint string `json:"fingerprint"`
}

// SSHInfo is how to reach a running sandbox's sshd: through the authenticated
// WebSocket tunnel at TunnelURL.
type SSHInfo struct {
	Host      string `json:"host"`
	Port      int    `json:"port"`
	User      string `json:"user"`
	GuestIP   string `json:"guest_ip"`
	Transport string `json:"transport"`
	TunnelURL string `json:"tunnel_url"`
	// ProxyJump and Command are nil: the tunnel replaced the jump host.
	ProxyJump    *string            `json:"proxy_jump"`
	Command      *string            `json:"command"`
	Certificates SSHCertificateInfo `json:"certificates"`

	// Sudo is the effective sudo setting of the login user.
	Sudo bool `json:"sudo,omitempty"`
	// APIHost is the host the request came in on; every REST URL uses it.
	APIHost string `json:"api_host,omitempty"`
	// TunnelHost is the host of TunnelURL: your verified hostname, else the API
	// host. WhiteLabel is true for the former.
	TunnelHost string `json:"tunnel_host,omitempty"`
	WhiteLabel bool   `json:"white_label,omitempty"`
	// HostKey is nil when the guest could not be reached or HostKey was off.
	HostKey *SSHHostKey `json:"host_key,omitempty"`
	// KnownHosts is one known_hosts line for HostKey, or empty. SSHConfig is a
	// ready Host block using the tunnel as ProxyCommand; it pins the host key
	// when one was available.
	KnownHosts string `json:"known_hosts,omitempty"`
	SSHConfig  string `json:"ssh_config,omitempty"`
}

// SSHInfo returns the SSH connection details of a running sandbox
// (GET /sandboxes/:id/ssh-info, scope sandboxes:read).
func (s *SandboxesService) SSHInfo(ctx context.Context, id string) (*SSHInfo, error) {
	return s.SSHInfoWith(ctx, id, SSHInfoOptions{})
}

// SSHInfoOptions tune SSHInfoWith.
type SSHInfoOptions struct {
	// SkipHostKey skips reading the host key from the guest (faster; the result
	// has no HostKey or KnownHosts).
	SkipHostKey bool
}

// SSHInfoWith is SSHInfo with options.
func (s *SandboxesService) SSHInfoWith(ctx context.Context, id string, opts SSHInfoOptions) (*SSHInfo, error) {
	q := map[string]string{}
	if opts.SkipHostKey {
		q["host_key"] = "false"
	}
	var out SSHInfo
	if err := s.client.getJSON(ctx, "/sandboxes/"+url.PathEscape(id)+"/ssh-info"+buildQuery(q), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// InstallSSHKeyInput is the body of installing a key into a sandbox.
type InstallSSHKeyInput struct {
	// PublicKey is an OpenSSH public key (ssh-ed25519, ssh-rsa, ecdsa-sha2-*, sk-*).
	PublicKey string `json:"public_key"`
	// Certificate asks for a short-lived certificate instead of a key that
	// stays authorized; the call then returns the certificate.
	Certificate bool `json:"certificate,omitempty"`
	// TTLSeconds applies to Certificate only.
	TTLSeconds int `json:"ttl_seconds,omitempty"`
}

// InstallSSHKey installs a public key in a running sandbox's authorized keys
// (POST /sandboxes/:id/ssh-keys, scope sandboxes:exec). It returns nil on the
// plain form (204). With Certificate set it returns the signed certificate,
// the same as IssueSSHCertificate.
func (s *SandboxesService) InstallSSHKey(ctx context.Context, id string, in InstallSSHKeyInput) (*SSHCertificate, error) {
	if in.PublicKey == "" {
		return nil, errors.New("public_key is required")
	}
	path := "/sandboxes/" + url.PathEscape(id) + "/ssh-keys"
	if !in.Certificate {
		return nil, s.client.postJSON(ctx, path, in, nil)
	}
	var out apiResponse[SSHCertificate]
	if err := s.client.postJSON(ctx, path, in, &out); err != nil {
		return nil, err
	}
	return &out.Data, nil
}
