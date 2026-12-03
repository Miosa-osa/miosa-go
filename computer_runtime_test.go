package miosa_test

import (
	"context"
	"encoding/json"
	"testing"

	miosa "github.com/Miosa-osa/miosa-go/v2"
)

func TestComputersCreateSendsTheRuntime(t *testing.T) {
	client, rec := newFixedClient(t, 201, map[string]interface{}{"id": "c1", "name": "desk", "status": "provisioning"})
	if _, err := client.Computers.Create(context.Background(), miosa.CreateComputerInput{
		Name:    "desk",
		Runtime: miosa.ComputerRuntimeSoma,
	}); err != nil {
		t.Fatal(err)
	}
	var body map[string]interface{}
	if err := json.Unmarshal(rec.Last(t).Raw, &body); err != nil {
		t.Fatal(err)
	}
	if body["runtime"] != "soma" {
		t.Fatalf("runtime = %v, want soma (body: %s)", body["runtime"], rec.Last(t).Raw)
	}
}

func TestComputersCreateOmitsAnUnsetRuntime(t *testing.T) {
	client, rec := newFixedClient(t, 201, map[string]interface{}{"id": "c1", "name": "desk", "status": "provisioning"})
	if _, err := client.Computers.Create(context.Background(), miosa.CreateComputerInput{Name: "desk"}); err != nil {
		t.Fatal(err)
	}
	var body map[string]interface{}
	if err := json.Unmarshal(rec.Last(t).Raw, &body); err != nil {
		t.Fatal(err)
	}
	if _, ok := body["runtime"]; ok {
		t.Fatalf("an unset runtime must be left to the platform default: %s", rec.Last(t).Raw)
	}
}
