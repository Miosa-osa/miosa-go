package miosa_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	miosa "github.com/Miosa-osa/miosa-go/v2"
)

func settingsDoc(effectiveUser string) map[string]interface{} {
	return map[string]interface{}{"data": map[string]interface{}{
		"scope":     map[string]interface{}{"type": "sandbox", "id": "sb1"},
		"overrides": map[string]interface{}{"enabled": nil, "login_user": "dev", "sudo": nil, "principal_format": nil, "default_ttl_seconds": nil, "max_ttl_seconds": nil, "extensions": nil, "critical_options": nil, "allowed_key_types": nil},
		"effective": map[string]interface{}{"enabled": true, "login_user": effectiveUser, "sudo": true, "principal_format": "sandbox-{sandbox_id}", "default_ttl_seconds": 900, "max_ttl_seconds": 3600,
			"extensions": []string{"permit-pty"}, "critical_options": map[string]interface{}{"source-address": "10.0.0.0/8"}, "allowed_key_types": []string{"ssh-ed25519"}},
		"limits": map[string]interface{}{"max_ttl_seconds": 43200, "extensions": []string{"permit-pty", "permit-port-forwarding"}, "key_types": []string{"ssh-ed25519"}},
	}}
}

func TestSSHSettingsAtEveryLevel(t *testing.T) {
	c, rec := newFixedClient(t, 200, settingsDoc("dev"))
	ctx := context.Background()
	for _, tc := range []struct {
		scope miosa.SSHScope
		path  string
	}{
		{miosa.SSHOrganization(), "/ssh/settings"},
		{miosa.SSHWorkspace("w1"), "/workspaces/w1/ssh-settings"},
		{miosa.SSHEnvironment("e1"), "/environments/e1/ssh-settings"},
		{miosa.SSHSandbox("sb1"), "/sandboxes/sb1/ssh-settings"},
	} {
		view, err := c.SSH.Settings(ctx, tc.scope)
		if err != nil {
			t.Fatalf("%s: %v", tc.path, err)
		}
		assertReq(t, rec.Last(t), "GET", tc.path)
		if view.Overrides.LoginUser == nil || *view.Overrides.LoginUser != "dev" || view.Overrides.Sudo != nil {
			t.Errorf("overrides = %+v: nil means inherit", view.Overrides)
		}
		if view.Effective.LoginUser == nil || *view.Effective.MaxTTLSeconds != 3600 || view.Limits.MaxTTLSeconds != 43200 ||
			view.Effective.CriticalOptions["source-address"] != "10.0.0.0/8" || view.Scope.Type != "sandbox" {
			t.Errorf("view = %+v", view)
		}
		if _, err := c.SSH.SetSettings(ctx, tc.scope, miosa.SSHSettingsInput{}); err != nil {
			t.Fatal(err)
		}
		assertReq(t, rec.Last(t), "PUT", tc.path)
	}
}

func TestSSHSettingsInputSendsOnlyWhatIsSet(t *testing.T) {
	c, rec := newFixedClient(t, 200, settingsDoc("deploy"))
	ctx := context.Background()
	user, off, ttl := "deploy", false, 7200
	_, err := c.SSH.SetSettings(ctx, miosa.SSHWorkspace("w1"), miosa.SSHSettingsInput{
		LoginUser: &user, Sudo: &off, MaxTTLSeconds: &ttl,
		Extensions:      []string{"permit-pty"},
		CriticalOptions: map[string]string{"source-address": "203.0.113.0/24"},
		Inherit:         []string{"principal_format", "allowed_key_types"},
	})
	if err != nil {
		t.Fatal(err)
	}
	b := rec.Last(t).Body(t)
	if b["login_user"] != "deploy" || b["sudo"] != false || b["max_ttl_seconds"] != 7200.0 || len(b) != 7 {
		t.Fatalf("body = %v", b)
	}
	for _, name := range []string{"principal_format", "allowed_key_types"} {
		if v, has := b[name]; !has || v != nil {
			t.Errorf("%s must be sent as null to inherit: %v", name, b)
		}
	}
	if _, has := b["enabled"]; has {
		t.Errorf("an unset member must not be sent: %v", b)
	}

	// Turning SSH off.
	f := false
	if _, err := c.SSH.SetSettings(ctx, miosa.SSHOrganization(), miosa.SSHSettingsInput{Enabled: &f}); err != nil {
		t.Fatal(err)
	}
	if b := rec.Last(t).Body(t); len(b) != 1 || b["enabled"] != false {
		t.Fatalf("disable body = %v", b)
	}
}

func TestSSHResetSettingsAndErrors(t *testing.T) {
	c, rec := newFixedClient(t, 204, nil)
	ctx := context.Background()
	if err := c.SSH.ResetSettings(ctx, miosa.SSHSandbox("sb1")); err != nil {
		t.Fatal(err)
	}
	assertReq(t, rec.Last(t), "DELETE", "/sandboxes/sb1/ssh-settings")
	if err := c.SSH.ResetSettings(ctx, miosa.SSHOrganization()); err == nil {
		t.Fatal("the organization level cannot be deleted")
	}

	bad, _ := newFixedClient(t, 422, errorEnvelope(miosa.CodeInvalidSSHSetting, "login_user is not valid", map[string]interface{}{"field": "login_user"}))
	user := "Bad User"
	_, err := bad.SSH.SetSettings(ctx, miosa.SSHOrganization(), miosa.SSHSettingsInput{LoginUser: &user})
	if !miosa.IsCode(err, miosa.CodeInvalidSSHSetting) {
		t.Fatalf("err = %v", err)
	}
	off, _ := newFixedClient(t, 403, errorEnvelope(miosa.CodeSSHDisabled, "ssh is off", nil))
	if _, err := off.Sandboxes.SSHInfo(ctx, "sb1"); !miosa.IsCode(err, miosa.CodeSSHDisabled) {
		t.Fatalf("err = %v", err)
	}
}

func TestSSHCertificateAuthority(t *testing.T) {
	c, rec := newHandlerClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "GET":
			writeJSON(w, 200, map[string]interface{}{"data": map[string]interface{}{
				"source": "tenant", "platform_public_key": "ssh-ed25519 PLATFORM",
				"authorities": []map[string]interface{}{
					{"id": "a1", "public_key": "ssh-ed25519 MINE", "fingerprint": "SHA256:mine", "status": "active", "source": "registered"},
					{"id": "a0", "public_key": "ssh-ed25519 OLD", "fingerprint": "SHA256:old", "status": "retiring", "source": "registered", "retire_after": "2026-10-10T01:00:00Z"}},
				"trusted_by_guests": "ssh-ed25519 MINE\nssh-ed25519 OLD\n",
			}})
		case r.Method == "DELETE":
			w.WriteHeader(204)
		default:
			writeJSON(w, 201, map[string]interface{}{"data": map[string]interface{}{"id": "a2", "public_key": "ssh-ed25519 NEW", "fingerprint": "SHA256:new", "status": "active", "source": "generated"}})
		}
	})
	ctx := context.Background()
	st, err := c.SSH.CA(ctx)
	if err != nil || st.Source != "tenant" || len(st.Authorities) != 2 || st.Authorities[1].Status != "retiring" ||
		len(st.TrustedByGuests) != 2 || st.TrustedByGuests[1] != "ssh-ed25519 OLD" {
		t.Fatalf("ca = %+v, %v", st, err)
	}

	a, err := c.SSH.RegisterCA(ctx, miosa.SSHCAInput{Generate: true})
	if err != nil || a.Source != "generated" || a.Fingerprint != "SHA256:new" {
		t.Fatalf("register = %+v, %v", a, err)
	}
	assertReq(t, rec.Last(t), "POST", "/ssh/ca")
	if b := rec.Last(t).Body(t); b["generate"] != true || len(b) != 1 {
		t.Fatalf("register body = %v", b)
	}
	if _, err := c.SSH.RegisterCA(ctx, miosa.SSHCAInput{}); err == nil {
		t.Fatal("registering needs a key or Generate")
	}

	overlap := 120
	if _, err := c.SSH.RotateCA(ctx, miosa.SSHCAInput{PrivateKey: "KEY", OverlapMinutes: &overlap}); err != nil {
		t.Fatal(err)
	}
	assertReq(t, rec.Last(t), "POST", "/ssh/ca/rotate")
	if b := rec.Last(t).Body(t); b["overlap_minutes"] != 120.0 || b["private_key"] != "KEY" {
		t.Fatalf("rotate body = %v", b)
	}

	// Registering never sends an overlap even if the caller set one.
	if _, err := c.SSH.RegisterCA(ctx, miosa.SSHCAInput{Generate: true, OverlapMinutes: &overlap}); err != nil {
		t.Fatal(err)
	}
	if _, has := rec.Last(t).Body(t)["overlap_minutes"]; has {
		t.Fatal("register must not send overlap_minutes")
	}

	if err := c.SSH.RemoveCA(ctx, nil); err != nil {
		t.Fatal(err)
	}
	assertReq(t, rec.Last(t), "DELETE", "/ssh/ca")
	if len(rec.Last(t).Raw) != 0 {
		t.Fatalf("a default removal sends no body: %q", rec.Last(t).Raw)
	}
	if err := c.SSH.RemoveCA(ctx, &overlap); err != nil {
		t.Fatal(err)
	}
	if rec.Last(t).Body(t)["overlap_minutes"] != 120.0 {
		t.Fatalf("remove body = %s", rec.Last(t).Raw)
	}
}

func TestSSHCAErrorCodes(t *testing.T) {
	for _, tc := range []struct {
		status int
		code   string
	}{{409, miosa.CodeCAAlreadyRegistered}, {404, miosa.CodeNoActiveCA}, {422, miosa.CodeInvalidCAKey}, {422, miosa.CodeInvalidOverlap}} {
		c, _ := newFixedClient(t, tc.status, errorEnvelope(tc.code, "refused", nil))
		_, err := c.SSH.RotateCA(context.Background(), miosa.SSHCAInput{Generate: true})
		if !miosa.IsCode(err, tc.code) {
			t.Errorf("status %d: err = %v", tc.status, err)
		}
	}
}

func TestSSHHostsWhiteLabel(t *testing.T) {
	host := map[string]interface{}{"id": "h1", "hostname": "ssh.example.com", "verification_token": "tok123", "status": "pending"}
	c, rec := newHandlerClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "DELETE":
			w.WriteHeader(204)
		case strings.HasSuffix(r.URL.Path, "/verify"):
			host["status"], host["verified_at"] = "verified", "2026-10-10T00:00:00Z"
			writeJSON(w, 200, map[string]interface{}{"data": host})
		case r.Method == "POST":
			writeJSON(w, 201, map[string]interface{}{"data": host})
		default:
			writeJSON(w, 200, map[string]interface{}{"data": []interface{}{host}})
		}
	})
	ctx := context.Background()
	h, err := c.SSH.AddHost(ctx, "ssh.example.com")
	if err != nil || h.Verified() {
		t.Fatalf("add = %+v, %v", h, err)
	}
	if rec.Last(t).Body(t)["hostname"] != "ssh.example.com" {
		t.Fatalf("body = %s", rec.Last(t).Raw)
	}
	name, value := h.VerificationRecord()
	if name != "_miosa-ssh-verify.ssh.example.com" || value != "tok123" {
		t.Fatalf("record = %s %s", name, value)
	}
	v, err := c.SSH.VerifyHost(ctx, "h1")
	if err != nil || !v.Verified() || v.VerifiedAt == "" {
		t.Fatalf("verify = %+v, %v", v, err)
	}
	assertReq(t, rec.Last(t), "POST", "/ssh/hosts/h1/verify")
	list, err := c.SSH.Hosts(ctx)
	if err != nil || len(list) != 1 {
		t.Fatalf("list = %+v, %v", list, err)
	}
	if err := c.SSH.RemoveHost(ctx, "h1"); err != nil {
		t.Fatal(err)
	}
	assertReq(t, rec.Last(t), "DELETE", "/ssh/hosts/h1")
	if _, err := c.SSH.AddHost(ctx, ""); err == nil {
		t.Fatal("empty hostname must fail")
	}
}

func TestSSHAuthorizedKeysAndEndUsers(t *testing.T) {
	key := map[string]interface{}{"id": "k1", "sandbox_id": "sb1", "label": "laptop", "public_key": "ssh-ed25519 AAA", "fingerprint": "SHA256:x",
		"login_user": "dev", "external_user_id": "end-user-42", "expires_at": "2026-10-11T00:00:00Z"}
	c, rec := newHandlerClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "POST":
			writeJSON(w, 201, map[string]interface{}{"data": key})
		case "DELETE":
			if strings.Contains(r.URL.Path, "/ssh/end-users/") {
				writeJSON(w, 200, map[string]interface{}{"data": []interface{}{key}})
				return
			}
			revoked := map[string]interface{}{}
			for k, v := range key {
				revoked[k] = v
			}
			revoked["revoked_at"], revoked["guest_removed"] = "2026-10-10T00:00:00Z", false
			writeJSON(w, 200, map[string]interface{}{"data": revoked})
		default:
			writeJSON(w, 200, map[string]interface{}{"data": []interface{}{key}})
		}
	})
	ctx := context.Background()
	added, err := c.Sandboxes.AddAuthorizedKey(ctx, "sb1", miosa.AddAuthorizedKeyInput{
		PublicKey: "ssh-ed25519 AAA", Label: "laptop", ExpiresInSeconds: 86400, ExternalUserID: "end-user-42"})
	if err != nil || added.ID != "k1" || added.LoginUser != "dev" {
		t.Fatalf("add = %+v, %v", added, err)
	}
	assertReq(t, rec.Last(t), "POST", "/sandboxes/sb1/authorized-keys")
	if b := rec.Last(t).Body(t); b["label"] != "laptop" || b["expires_in_seconds"] != 86400.0 || b["external_user_id"] != "end-user-42" {
		t.Fatalf("body = %v", b)
	}
	if _, err := c.Sandboxes.AddAuthorizedKey(ctx, "sb1", miosa.AddAuthorizedKeyInput{PublicKey: "k", ExpiresInSeconds: 60, ExpiresAt: "2026-10-11T00:00:00Z"}); err == nil {
		t.Fatal("both expiry forms must fail locally")
	}
	if _, err := c.Sandboxes.AddAuthorizedKey(ctx, "sb1", miosa.AddAuthorizedKeyInput{}); err == nil {
		t.Fatal("a key is required")
	}

	keys, err := c.Sandboxes.AuthorizedKeys(ctx, "sb1", true)
	if err != nil || len(keys) != 1 || rec.Last(t).RawQuery != "include_revoked=true" {
		t.Fatalf("list = %+v, %v, query %q", keys, err, rec.Last(t).RawQuery)
	}
	if _, err := c.Sandboxes.AuthorizedKeys(ctx, "sb1", false); err != nil || rec.Last(t).RawQuery != "" {
		t.Fatalf("active-only list must send no query: %q", rec.Last(t).RawQuery)
	}

	rev, err := c.Sandboxes.RevokeAuthorizedKey(ctx, "sb1", "k1")
	if err != nil || rev.RevokedAt == "" || rev.GuestRemoved == nil || *rev.GuestRemoved {
		t.Fatalf("revoke = %+v, %v", rev, err)
	}
	assertReq(t, rec.Last(t), "DELETE", "/sandboxes/sb1/authorized-keys/k1")

	user, err := c.SSH.EndUserKeys(ctx, "end-user-42")
	if err != nil || len(user) != 1 {
		t.Fatalf("end user keys = %+v, %v", user, err)
	}
	assertReq(t, rec.Last(t), "GET", "/ssh/end-users/end-user-42/keys")
	gone, err := c.SSH.RevokeEndUserKeys(ctx, "end-user-42")
	if err != nil || len(gone) != 1 {
		t.Fatalf("revoke end user = %+v, %v", gone, err)
	}
	assertReq(t, rec.Last(t), "DELETE", "/ssh/end-users/end-user-42/keys")
}

func TestSSHInfoCarriesConnectionDetails(t *testing.T) {
	c, rec := newFixedClient(t, 200, map[string]interface{}{
		"host": "sb1", "port": 22, "user": "dev", "sudo": false, "transport": "websocket",
		"api_host": "api.miosa.ai", "tunnel_host": "ssh.example.com", "white_label": true,
		"tunnel_url":  "wss://ssh.example.com/api/v1/sandboxes/sb1/ssh-tunnel",
		"host_key":    map[string]interface{}{"type": "ssh-ed25519", "public_key": "ssh-ed25519 AAAA", "fingerprint": "SHA256:abc"},
		"known_hosts": "sb1 ssh-ed25519 AAAA", "ssh_config": "Host sb1\n  ProxyCommand miosa ssh-tunnel %h\n",
		"certificates": map[string]interface{}{"available": true, "principal": "acme-sb1", "principal_template": "acme-{sandbox_id}",
			"default_ttl_seconds": 600, "max_ttl_seconds": 7200, "extensions": []string{"permit-pty"}, "critical_options": map[string]interface{}{"source-address": "10.0.0.0/8"}},
	})
	info, err := c.Sandboxes.SSHInfoWith(context.Background(), "sb1", miosa.SSHInfoOptions{SkipHostKey: true})
	if err != nil {
		t.Fatal(err)
	}
	if rec.Last(t).RawQuery != "host_key=false" {
		t.Fatalf("query = %q", rec.Last(t).RawQuery)
	}
	if !info.WhiteLabel || info.TunnelHost != "ssh.example.com" || info.APIHost != "api.miosa.ai" || info.Sudo ||
		info.HostKey == nil || info.HostKey.Fingerprint != "SHA256:abc" || !strings.HasPrefix(info.KnownHosts, "sb1 ") ||
		!strings.Contains(info.SSHConfig, "ProxyCommand") ||
		info.Certificates.PrincipalTemplate != "acme-{sandbox_id}" || info.Certificates.MaxTTLSeconds != 7200 ||
		info.Certificates.CriticalOptions["source-address"] != "10.0.0.0/8" {
		t.Fatalf("info = %+v", info)
	}
	if _, err := c.Sandboxes.SSHInfo(context.Background(), "sb1"); err != nil || rec.Last(t).RawQuery != "" {
		t.Fatalf("plain SSHInfo must send no query: %q", rec.Last(t).RawQuery)
	}
}

func TestSSHCertificateTTLAndNewFields(t *testing.T) {
	c, rec := newFixedClient(t, 201, map[string]interface{}{"data": map[string]interface{}{
		"certificate": "ssh-ed25519-cert-v01@openssh.com AAAA", "principal": "acme-sb1", "user": "dev", "sudo": false,
		"ttl_seconds": 28800, "extensions": []string{"permit-pty"}, "critical_options": map[string]interface{}{"force-command": "/bin/true"},
		"ca_fingerprint": "SHA256:ca"}})
	ctx := context.Background()
	cert, err := c.Sandboxes.IssueSSHCertificate(ctx, "sb1", miosa.SSHCertificateInput{PublicKey: "ssh-ed25519 AAA", TTLSeconds: 28800})
	if err != nil {
		t.Fatalf("an organization may allow up to 12 hours: %v", err)
	}
	if cert.CAFingerprint != "SHA256:ca" || cert.CriticalOptions["force-command"] != "/bin/true" || cert.Sudo || cert.Extensions[0] != "permit-pty" {
		t.Fatalf("cert = %+v", cert)
	}
	if rec.Last(t).Body(t)["ttl_seconds"] != 28800.0 {
		t.Fatalf("body = %s", rec.Last(t).Raw)
	}
	if _, err := c.Sandboxes.IssueSSHCertificate(ctx, "sb1", miosa.SSHCertificateInput{PublicKey: "k", TTLSeconds: miosa.AbsoluteMaxSSHCertificateTTLSeconds + 1}); err == nil {
		t.Fatal("above 12 hours can never be valid")
	}
	bad, _ := newFixedClient(t, 422, errorEnvelope(miosa.CodeInvalidTTL, "ttl above the limit", map[string]interface{}{"details": map[string]interface{}{"max_ttl_seconds": 3600}}))
	if _, err := bad.Sandboxes.IssueSSHCertificate(ctx, "sb1", miosa.SSHCertificateInput{PublicKey: "k", TTLSeconds: 7200}); !miosa.IsCode(err, miosa.CodeInvalidTTL) {
		t.Fatalf("err = %v", err)
	}
	notAllowed, _ := newFixedClient(t, 400, errorEnvelope(miosa.CodeKeyTypeNotAllowed, "rsa not allowed", nil))
	if _, err := notAllowed.Sandboxes.IssueSSHCertificate(ctx, "sb1", miosa.SSHCertificateInput{PublicKey: "ssh-rsa AAA"}); !miosa.IsCode(err, miosa.CodeKeyTypeNotAllowed) {
		t.Fatalf("err = %v", err)
	}
}
