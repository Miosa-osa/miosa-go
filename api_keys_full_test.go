package miosa_test

import (
	"context"
	"net/http"
	"testing"

	miosa "github.com/Miosa-osa/miosa-go/v2"
)

func keyJSON(extra map[string]interface{}) map[string]interface{} {
	m := map[string]interface{}{
		"id": "k1", "name": "ci", "key_prefix": "msk_u_ab12", "last_four": "wxyz",
		"display": "ci msk_u_ab12cd...wxyz", "description": "for CI", "label": "ci",
		"metadata": map[string]interface{}{"team": "infra", "n": 3}, "project_id": "p1",
		"external_user_id": "end-user-42", "rate_limit_tier": "high", "last_used_ip": "203.0.113.9",
		"request_count": 41, "status": "active", "scopes": []string{"sandboxes:read"},
	}
	for k, v := range extra {
		m[k] = v
	}
	return m
}

func TestApiKeysCreateFullCustomization(t *testing.T) {
	c, rec := newFixedClient(t, 201, map[string]interface{}{"data": keyJSON(map[string]interface{}{"key": "msk_u_secret"})})
	res, err := c.ApiKeys.Create(context.Background(), miosa.CreateApiKeyInput{
		Name: "ci", Preset: "ci", Description: "for CI", Label: "ci",
		Metadata: map[string]interface{}{"team": "infra", "n": 3}, TTLSeconds: 3600,
		ProjectID: "p1", RateLimitTier: miosa.RateTierHigh, ExternalUserID: "end-user-42",
		Machine: &miosa.MachineKeyBinding{Kind: "sandbox", ID: "sb1", Lifecycle: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	b := rec.Last(t).Body(t)
	for k, want := range map[string]interface{}{
		"preset": "ci", "description": "for CI", "label": "ci", "ttl_seconds": 3600.0,
		"project_id": "p1", "rate_limit_tier": "high", "external_user_id": "end-user-42",
	} {
		if b[k] != want {
			t.Errorf("body[%s] = %v, want %v", k, b[k], want)
		}
	}
	if _, has := b["scopes"]; has {
		t.Errorf("a preset create must not send scopes: %v", b)
	}
	m := b["machine"].(map[string]interface{})
	if m["kind"] != "sandbox" || m["id"] != "sb1" || m["lifecycle"] != true {
		t.Errorf("machine = %v", m)
	}
	if res.Display != "ci msk_u_ab12cd...wxyz" || res.Description != "for CI" || res.Label != "ci" ||
		res.ProjectID != "p1" || res.ExternalUserID != "end-user-42" || res.RateLimitTier != "high" ||
		res.LastUsedIP != "203.0.113.9" || res.RequestCount != 41 || res.Metadata["team"] != "infra" || res.Key != "msk_u_secret" {
		t.Errorf("result = %+v", res)
	}
}

func TestApiKeysGetCarriesEndUser(t *testing.T) {
	c, rec := newFixedClient(t, 200, map[string]interface{}{"data": keyJSON(map[string]interface{}{
		"end_user": map[string]interface{}{"policy": map[string]interface{}{"quotas": map[string]interface{}{"max_sandboxes": 2}}, "quota": map[string]interface{}{"max_sandboxes": 5}},
	})})
	k, err := c.ApiKeys.Get(context.Background(), "k1")
	if err != nil || k.EndUser == nil || k.EndUser.Quota["max_sandboxes"] != 5.0 || k.EndUser.Policy == nil {
		t.Fatalf("key = %+v, %v", k, err)
	}
	assertReq(t, rec.Last(t), "GET", "/api-keys/k1")
}

func TestApiKeysUpdateSendsOnlyWhatIsSet(t *testing.T) {
	c, rec := newFixedClient(t, 200, map[string]interface{}{"data": keyJSON(nil)})
	ctx := context.Background()
	name, tier, ttl, ws := "renamed", "low", 600, "w1"
	if _, err := c.ApiKeys.Update(ctx, "k1", miosa.UpdateApiKeyInput{Name: &name, RateLimitTier: &tier, TTLSeconds: &ttl, WorkspaceID: &ws,
		Metadata: map[string]interface{}{"a": "b"}, Scopes: []string{"sandboxes:read"}}); err != nil {
		t.Fatal(err)
	}
	assertReq(t, rec.Last(t), "PATCH", "/api-keys/k1")
	b := rec.Last(t).Body(t)
	if len(b) != 6 || b["name"] != "renamed" || b["rate_limit_tier"] != "low" || b["ttl_seconds"] != 600.0 || b["workspace_id"] != "w1" {
		t.Fatalf("body = %v", b)
	}

	// An empty, non-nil allowlist clears it; nil leaves it alone.
	if _, err := c.ApiKeys.Update(ctx, "k1", miosa.UpdateApiKeyInput{AllowedIPs: []string{}}); err != nil {
		t.Fatal(err)
	}
	b = rec.Last(t).Body(t)
	if ips, ok := b["allowed_ips"].([]interface{}); !ok || len(ips) != 0 || len(b) != 1 {
		t.Fatalf("clearing the allowlist sent %v", b)
	}
	if _, err := c.ApiKeys.Update(ctx, "k1", miosa.UpdateApiKeyInput{Name: &name}); err != nil {
		t.Fatal(err)
	}
	if b := rec.Last(t).Body(t); len(b) != 1 {
		t.Fatalf("a rename must send only the name: %v", b)
	}
	empty := ""
	if _, err := c.ApiKeys.Update(ctx, "k1", miosa.UpdateApiKeyInput{Description: &empty}); err != nil {
		t.Fatal(err)
	}
	if b := rec.Last(t).Body(t); b["description"] != "" {
		t.Fatalf("an empty description must clear it: %v", b)
	}
}

func TestApiKeysEscalationAndNarrowingErrors(t *testing.T) {
	for _, tc := range []struct {
		status int
		code   string
	}{{403, miosa.CodeScopeEscalation}, {422, miosa.CodeAlreadyRestricted}, {409, miosa.CodeAPIKeyAlreadyRotated}} {
		c, _ := newFixedClient(t, tc.status, errorEnvelope(tc.code, "refused", map[string]interface{}{"details": map[string]interface{}{"scopes": []string{"connections:write"}}}))
		_, err := c.ApiKeys.Update(context.Background(), "k1", miosa.UpdateApiKeyInput{Scopes: []string{"connections:write"}})
		if !miosa.IsCode(err, tc.code) {
			t.Errorf("status %d: err = %v, want code %s", tc.status, err, tc.code)
		}
	}
}

func TestApiKeysEventsRotateWithAndPresets(t *testing.T) {
	c, rec := newHandlerClient(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/api-keys/k1/events":
			writeJSON(w, 200, map[string]interface{}{"data": []map[string]interface{}{
				{"id": "e1", "type": "api_key.auth_failed", "ts": "2026-10-10T00:00:00Z", "metadata": map[string]interface{}{"reason": "ip_not_allowed"}},
			}})
		case r.URL.Path == "/api-keys/k1/rotate":
			writeJSON(w, 201, map[string]interface{}{"data": keyJSON(map[string]interface{}{
				"id": "k2", "key": "msk_u_new", "replaces_key_id": "k1", "previous_key_valid_until": "2026-10-11T00:00:00Z"})})
		case r.URL.Path == "/api-keys/presets" && r.Method == "POST":
			writeJSON(w, 201, map[string]interface{}{"data": map[string]interface{}{"name": "builder", "scopes": []string{"sandboxes:*"}, "source": "custom"}})
		case r.URL.Path == "/api-keys/presets":
			writeJSON(w, 200, map[string]interface{}{"data": []map[string]interface{}{
				{"name": "ci", "scopes": []string{"sandboxes:create"}, "source": "builtin"},
				{"name": "builder", "scopes": []string{"sandboxes:*"}, "source": "custom"}}})
		default:
			w.WriteHeader(204)
		}
	})
	ctx := context.Background()
	ev, err := c.ApiKeys.Events(ctx, "k1", miosa.ApiKeyEventsOptions{Limit: 50, Type: "api_key.auth_failed"})
	if err != nil || len(ev) != 1 || ev[0].Metadata["reason"] != "ip_not_allowed" {
		t.Fatalf("events = %+v, %v", ev, err)
	}
	if q := rec.Last(t).RawQuery; q != "limit=50&type=api_key.auth_failed" {
		t.Fatalf("query = %q", q)
	}

	rot, err := c.ApiKeys.RotateWith(ctx, "k1", miosa.RotateInput{Name: "next", GracePeriodSeconds: 86400})
	if err != nil || rot.Key != "msk_u_new" || rot.PreviousKeyValidUntil != "2026-10-11T00:00:00Z" || rot.ReplacesKeyID != "k1" {
		t.Fatalf("rotate = %+v, %v", rot, err)
	}
	if b := rec.Last(t).Body(t); b["grace_period_seconds"] != 86400.0 || b["name"] != "next" {
		t.Fatalf("rotate body = %v", b)
	}

	p, err := c.ApiKeys.CreatePreset(ctx, miosa.CreatePresetInput{Name: "builder", Scopes: []string{"sandboxes:*"}})
	if err != nil || p.Source != "custom" {
		t.Fatalf("preset = %+v, %v", p, err)
	}
	list, _ := c.ApiKeys.Presets(ctx)
	if len(list) != 2 || list[0].Source != "builtin" {
		t.Fatalf("presets = %+v", list)
	}
	if err := c.ApiKeys.DeletePreset(ctx, "builder"); err != nil {
		t.Fatal(err)
	}
	assertReq(t, rec.Last(t), "DELETE", "/api-keys/presets/builder")
}

func TestServiceAccountScopeCeilingAndPresetKeys(t *testing.T) {
	c, rec := newFixedClient(t, 200, map[string]interface{}{"data": map[string]interface{}{
		"id": "sa1", "name": "ci", "scope_ceiling": []string{"sandboxes:*"}}})
	ctx := context.Background()
	sa, err := c.ServiceAccounts.Create(ctx, miosa.CreateServiceAccountInput{Name: "ci", ScopeCeiling: []string{"sandboxes:*"}})
	if err != nil || len(sa.ScopeCeiling) != 1 {
		t.Fatalf("account = %+v, %v", sa, err)
	}
	if b := rec.Last(t).Body(t); b["scope_ceiling"] == nil {
		t.Fatalf("create body = %v", b)
	}
	if _, err := c.ServiceAccounts.Update(ctx, "sa1", miosa.UpdateServiceAccountInput{ClearScopeCeiling: true}); err != nil {
		t.Fatal(err)
	}
	b := rec.Last(t).Body(t)
	if v, has := b["scope_ceiling"]; !has || v != nil || len(b) != 1 {
		t.Fatalf("clearing the ceiling must send null: %v", b)
	}
	if _, err := c.ServiceAccounts.Update(ctx, "sa1", miosa.UpdateServiceAccountInput{ScopeCeiling: []string{"sandboxes:read"}}); err != nil {
		t.Fatal(err)
	}
	if b := rec.Last(t).Body(t); len(b) != 1 || b["scope_ceiling"] == nil {
		t.Fatalf("lowering body = %v", b)
	}
	if _, err := c.ServiceAccounts.CreateKey(ctx, "sa1", miosa.ServiceAccountKeyInput{Preset: "ci", RateLimitTier: "max", Label: "ci", ProjectID: "p1"}); err != nil {
		t.Fatalf("a preset key needs no scopes: %v", err)
	}
	b = rec.Last(t).Body(t)
	if _, has := b["scopes"]; has || b["preset"] != "ci" || b["rate_limit_tier"] != "max" || b["project_id"] != "p1" {
		t.Fatalf("key body = %v", b)
	}
	if _, err := c.ServiceAccounts.CreateKey(ctx, "sa1", miosa.ServiceAccountKeyInput{}); err == nil {
		t.Fatal("a key with neither scopes nor preset must fail locally")
	}

	over, _ := newFixedClient(t, 422, errorEnvelope(miosa.CodeScopeCeilingExceeded, "above the ceiling", nil))
	if _, err := over.ServiceAccounts.CreateKey(ctx, "sa1", miosa.ServiceAccountKeyInput{Scopes: []string{"billing:write"}}); !miosa.IsCode(err, miosa.CodeScopeCeilingExceeded) {
		t.Fatalf("err = %v", err)
	}
}
