package miosa_test

// Contract test against the response recorded from the backend
// (sdks/contract-fixtures/recorded-2026-11-18). Every key the SDK model reads
// must be in the recorded body, at every level, and the value the model
// decodes must be the recorded one. A model field for a key the API does not
// send fails here instead of decoding to zero for customers.

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	miosa "github.com/Miosa-osa/miosa-go/v2"
	"gopkg.in/yaml.v3"
)

func recordedFixture(t *testing.T, method, path string) sprintFixture {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", "contract-fixtures", "recorded-2026-11-18"))
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(root, "manifest.yaml"))
	if err != nil {
		t.Fatalf("recorded fixtures manifest: %v", err)
	}
	var manifest sprintManifest
	if err := yaml.Unmarshal(raw, &manifest); err != nil {
		t.Fatalf("recorded fixtures manifest: %v", err)
	}
	for _, entry := range manifest.Fixtures {
		if entry.Method != method || entry.Path != path {
			continue
		}
		data, err := os.ReadFile(filepath.Join(root, entry.File))
		if err != nil {
			t.Fatalf("fixture %s: %v", entry.File, err)
		}
		var fx sprintFixture
		if err := yaml.Unmarshal(data, &fx); err != nil {
			t.Fatalf("fixture %s: %v", entry.File, err)
		}
		fx.Body = jsonNormalize(t, fx.Body)
		return fx
	}
	t.Fatalf("no recorded fixture for %s %s in %s", method, path, root)
	return sprintFixture{}
}

// jsonFields maps each JSON key a struct type reads to the field's type.
func jsonFields(typ reflect.Type) map[string]reflect.Type {
	fields := map[string]reflect.Type{}
	for i := 0; i < typ.NumField(); i++ {
		f := typ.Field(i)
		if !f.IsExported() {
			continue
		}
		name := strings.Split(f.Tag.Get("json"), ",")[0]
		if name == "-" {
			continue
		}
		if name == "" {
			name = f.Name
		}
		fields[name] = f.Type
	}
	return fields
}

// assertReadsRecorded fails for every key typ reads that recorded lacks, and
// for every value read that differs from the recorded one.
func assertReadsRecorded(t *testing.T, at string, typ reflect.Type, recorded, got interface{}) {
	t.Helper()
	for typ.Kind() == reflect.Pointer {
		typ = typ.Elem()
	}
	switch typ.Kind() {
	case reflect.Struct:
		rec, ok := recorded.(map[string]interface{})
		if !ok {
			t.Errorf("%s: the model reads an object, the response has %#v", at, recorded)
			return
		}
		g, _ := got.(map[string]interface{})
		for key, ft := range jsonFields(typ) {
			value, present := rec[key]
			if !present {
				t.Errorf("%s.%s: the model reads a key the response does not have", at, key)
				continue
			}
			assertReadsRecorded(t, at+"."+key, ft, value, g[key])
		}
	case reflect.Slice:
		rec, _ := recorded.([]interface{})
		g, _ := got.([]interface{})
		if len(rec) != len(g) {
			t.Errorf("%s: %d items recorded, %d decoded", at, len(rec), len(g))
			return
		}
		for i := range rec {
			assertReadsRecorded(t, fmt.Sprintf("%s[%d]", at, i), typ.Elem(), rec[i], g[i])
		}
	default:
		if !reflect.DeepEqual(recorded, got) {
			t.Errorf("%s: recorded %#v, the model decoded %#v", at, recorded, got)
		}
	}
}

// creditUsageKeys are the keys of GET /credits/usage every SDK model reads; the
// others repeat these figures under the names earlier releases read.
var creditUsageKeys = []string{"usage", "from", "to", "total_credits", "by_family"}

func TestCreditUsageReadsTheRecordedResponse(t *testing.T) {
	fx := recordedFixture(t, "get", "/credits/usage")
	c, rec := serveFixture(t, fx, false)

	got, err := c.Credits.Usage(bg())
	if err != nil {
		t.Fatal(err)
	}

	assertReq(t, rec.Last(t), "GET", fx.Path)
	model := reflect.TypeOf(miosa.CreditUsage{})
	assertReadsRecorded(t, "$", model, fx.Body, jsonOf(t, got))

	fields := jsonFields(model)
	for _, key := range creditUsageKeys {
		if _, ok := fields[key]; !ok {
			t.Errorf("CreditUsage does not read %q", key)
		}
	}
	if usage, ok := fields["usage"]; ok {
		rowFields := jsonFields(usage.Elem())
		row := fx.Body.(map[string]interface{})["usage"].([]interface{})[0].(map[string]interface{})
		for key := range row {
			if _, ok := rowFields[key]; !ok {
				t.Errorf("CreditUsageRow does not read %q", key)
			}
		}
	}
}
