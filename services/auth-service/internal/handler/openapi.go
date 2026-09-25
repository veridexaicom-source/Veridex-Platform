package handler

import (
	_ "embed"
	"net/http"
)

//go:embed openapi.json
var openAPISpec []byte

// OpenAPI serves the static OpenAPI 3.1 spec (Phase 11, EG116). Embedded at
// build time rather than fetched from a ConfigMap so it can never drift from
// the code it describes without a rebuild.
func OpenAPI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write(openAPISpec)
}
