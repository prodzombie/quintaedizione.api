package v2

import (
	_ "embed"
	"net/http"
)

//go:embed openapi.yaml
var document []byte

func ServeOpenAPI(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/yaml")
	_, _ = w.Write(document)
}
