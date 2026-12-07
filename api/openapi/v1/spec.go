package v1

import (
	_ "embed"
	"net/http"
)

//go:embed openapi.yaml
var document []byte

// ServeOpenAPI serves the contract for the v1 HTTP API.
func ServeOpenAPI(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/yaml")
	_, _ = w.Write(document)
}
