package voiceml

import (
	"encoding/json"
	"net/http"
	"os"
	"regexp"
	"testing"
)

// TestIdempotencyKeyMatchesSpec checks acceptsIdempotencyKey against the
// vendored spec: the header is sent on exactly the operations that declare
// the IdempotencyKey parameter.
func TestIdempotencyKeyMatchesSpec(t *testing.T) {
	b, err := os.ReadFile("testdata/voiceml-openapi.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Paths map[string]map[string]json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	type param struct {
		Ref string `json:"$ref"`
	}
	declares := func(raw json.RawMessage) bool {
		var op struct {
			Parameters []param `json:"parameters"`
		}
		if err := json.Unmarshal(raw, &op); err != nil {
			t.Fatal(err)
		}
		for _, p := range op.Parameters {
			if p.Ref == "#/components/parameters/IdempotencyKey" {
				return true
			}
		}
		return false
	}
	placeholder := regexp.MustCompile(`\{[^}]+\}`)
	declared, ops := 0, 0
	for path, item := range doc.Paths {
		concrete := placeholder.ReplaceAllString(path, "XX1")
		for method, raw := range item {
			if method == "parameters" {
				var shared []param
				if err := json.Unmarshal(raw, &shared); err != nil {
					t.Fatal(err)
				}
				for _, p := range shared {
					if p.Ref == "#/components/parameters/IdempotencyKey" {
						t.Errorf("%s declares Idempotency-Key at path level", path)
					}
				}
				continue
			}
			ops++
			want := declares(raw)
			if want {
				declared++
			}
			m := map[string]string{"get": http.MethodGet, "post": http.MethodPost, "put": http.MethodPut, "delete": http.MethodDelete, "patch": http.MethodPatch}[method]
			if got := acceptsIdempotencyKey(m, concrete); got != want {
				t.Errorf("%s %s: SDK sends Idempotency-Key=%v, spec declares %v", method, path, got, want)
			}
		}
	}
	if ops != 356 || declared != 55 {
		t.Errorf("checked %d operations, %d declare the header; want 356 operations and 55 declaring operations", ops, declared)
	}
	t.Logf("%d of %d operations declare Idempotency-Key", declared, ops)
}
