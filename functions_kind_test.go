package miosa_test

import (
	"context"
	"testing"

	miosa "github.com/Miosa-osa/miosa-go/v2"
)

func TestFunctionsCreateSendsKindEntrypointAndSizing(t *testing.T) {
	client, rec := newFixedClient(t, 201, map[string]interface{}{"data": map[string]interface{}{
		"id": "f1", "name": "hook", "kind": "http", "runtime": "node", "serving": false, "serving_reason": "no_fn_hosts", "pool_version": 1,
	}})
	got, err := client.Functions.Create(context.Background(), miosa.CreateFunctionInput{
		Name: "hook", Kind: "http", Code: "export default () => new Response('ok')", Entrypoint: "index.js",
		MemoryMB: 512, TimeoutSec: 10, WorkspaceID: "ws1", ProjectID: "p1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Kind != "http" || got.Serving == nil || *got.Serving || got.ServingReason != "no_fn_hosts" || got.PoolVersion != 1 {
		t.Fatalf("response = %+v", got)
	}
	last := rec.Last(t)
	assertReq(t, last, "POST", "/functions")
	b := last.Body(t)
	if b["kind"] != "http" || b["entrypoint"] != "index.js" || b["memory_mb"] != float64(512) || b["timeout_sec"] != float64(10) ||
		b["workspace_id"] != "ws1" || b["project_id"] != "p1" {
		t.Fatalf("body = %v", b)
	}
}

func TestFunctionsCreateWithoutKindSendsNone(t *testing.T) {
	client, rec := newFixedClient(t, 201, map[string]interface{}{"data": map[string]interface{}{"id": "f1", "name": "old"}})
	if _, err := client.Functions.Create(context.Background(), miosa.CreateFunctionInput{Name: "old", Code: "x"}); err != nil {
		t.Fatal(err)
	}
	b := rec.Last(t).Body(t)
	for _, k := range []string{"kind", "entrypoint", "memory_mb", "timeout_sec"} {
		if _, has := b[k]; has {
			t.Fatalf("%s must be omitted when unset: %v", k, b)
		}
	}
}

func TestFunctionsUpdateSendsStateAndSizing(t *testing.T) {
	client, rec := newFixedClient(t, 200, map[string]interface{}{"data": map[string]interface{}{"id": "f1", "name": "hook", "serving": true}})
	if _, err := client.Functions.Update(context.Background(), "f1", miosa.UpdateFunctionInput{State: "disabled", TimeoutSec: 20, Entrypoint: "app.js", MemoryMB: 512}); err != nil {
		t.Fatal(err)
	}
	last := rec.Last(t)
	assertReq(t, last, "PATCH", "/functions/f1")
	b := last.Body(t)
	if b["state"] != "disabled" || b["timeout_sec"] != float64(20) || b["entrypoint"] != "app.js" || b["memory_mb"] != float64(512) {
		t.Fatalf("body = %v", b)
	}
}

func TestFunctionsCreateFromAnUploadedProject(t *testing.T) {
	client, rec := newFixedClient(t, 201, map[string]interface{}{"data": map[string]interface{}{
		"id": "f1", "name": "hook", "kind": "http", "serving": false, "serving_reason": "building",
		"build": map[string]interface{}{
			"id": "b1", "state": "failed", "log_tail": []string{"[build] npm ERR! 404"},
			"error": map[string]interface{}{"code": "install_failed", "hint": "npm could not find left-pad."},
		},
	}})
	got, err := client.Functions.Create(context.Background(), miosa.CreateFunctionInput{
		Name: "hook", Kind: "http", Source: &miosa.FunctionSource{Type: "upload", UploadID: "up1"},
	})
	if err != nil {
		t.Fatal(err)
	}
	b := rec.Last(t).Body(t)
	src, _ := b["source"].(map[string]interface{})
	if src["type"] != "upload" || src["upload_id"] != "up1" {
		t.Fatalf("body = %v", b)
	}
	if _, has := b["code"]; has {
		t.Fatalf("no code is sent for a project: %v", b)
	}
	if got.Build == nil || got.Build.State != "failed" || got.Build.Error == nil || got.Build.Error.Code != "install_failed" ||
		got.Build.Error.Hint != "npm could not find left-pad." || len(got.Build.LogTail) != 1 {
		t.Fatalf("build = %+v", got.Build)
	}
}

func TestFunctionsUpdateFromAnUploadedProject(t *testing.T) {
	client, rec := newFixedClient(t, 200, map[string]interface{}{"data": map[string]interface{}{"id": "f1"}})
	if _, err := client.Functions.Update(context.Background(), "f1", miosa.UpdateFunctionInput{
		Source: &miosa.FunctionSource{Type: "upload", UploadID: "up2"}, TimeoutSec: 20,
	}); err != nil {
		t.Fatal(err)
	}
	b := rec.Last(t).Body(t)
	src, _ := b["source"].(map[string]interface{})
	if src["upload_id"] != "up2" || b["timeout_sec"] != float64(20) || len(b) != 2 {
		t.Fatalf("body = %v", b)
	}
}
