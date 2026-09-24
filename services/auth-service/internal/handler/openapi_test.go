package handler

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
)

func TestOpenAPI_ValidJSON(t *testing.T) {
	req := httptest.NewRequest("GET", "/openapi.json", nil)
	w := httptest.NewRecorder()
	OpenAPI(w, req)

	if w.Code != 200 {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	if ct := w.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}

	var spec map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &spec); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if spec["openapi"] != "3.1.0" {
		t.Errorf("openapi version = %v, want 3.1.0", spec["openapi"])
	}
	paths, ok := spec["paths"].(map[string]interface{})
	if !ok || len(paths) == 0 {
		t.Fatal("expected non-empty paths object")
	}
	for _, want := range []string{"/v1/user/info", "/v1/admin/users", "/internal/v1/audit/log", "/v1/token/create"} {
		if _, ok := paths[want]; !ok {
			t.Errorf("missing path %q in spec", want)
		}
	}
}
