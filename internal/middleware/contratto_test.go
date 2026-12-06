package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestContratto(t *testing.T) {
	doc, _, err := LoadOpenAPISpec("Dnd_swagger_v1.yaml")
	if err != nil {
		t.Fatalf("specifica: %v", err)
	}
	h, err := Contratto(doc, OrdineProprieta("Dnd_swagger_v1.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	h(rec, httptest.NewRequest(http.MethodGet, "/openapi.json", nil))
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("stato %d, tipo %q", rec.Code, rec.Header().Get("Content-Type"))
	}
	var c struct {
		OpenAPI    string `json:"openapi"`
		Components struct {
			Schemas map[string]json.RawMessage `json:"schemas"`
		} `json:"components"`
		Paths map[string]json.RawMessage `json:"paths"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &c); err != nil {
		t.Fatalf("JSON: %v", err)
	}
	if c.OpenAPI == "" || c.Components.Schemas["DatiClasse"] == nil || c.Components.Schemas["Modificatore"] == nil || c.Paths["/contenuti"] == nil {
		t.Fatalf("contratto incompleto: openapi %q, %d schemi, %d percorsi", c.OpenAPI, len(c.Components.Schemas), len(c.Paths))
	}
	// l'ordine delle proprietà come nello swagger (x-ordine), anche per uno
	// schema fatto di allOf (Incantesimo = DatiIncantesimo + id)
	ordineDi := func(nome string) []string {
		var s struct {
			Ordine []string `json:"x-ordine"`
		}
		json.Unmarshal(c.Components.Schemas[nome], &s)
		return s.Ordine
	}
	if o := ordineDi("Attacco"); len(o) < 5 || o[0] != "tipo-effetto-spell" || o[1] != "id" || o[2] != "nome" {
		t.Errorf("x-ordine di Attacco: %v", o)
	}
	if o := ordineDi("Incantesimo"); len(o) < 10 || o[0] != "nome" {
		t.Errorf("x-ordine di Incantesimo: %v", o)
	}
	// con l'ETag giusto: 304 senza corpo
	etag := rec.Header().Get("ETag")
	if etag == "" {
		t.Fatal("manca l'ETag")
	}
	req := httptest.NewRequest(http.MethodGet, "/openapi.json", nil)
	req.Header.Set("If-None-Match", etag)
	rec = httptest.NewRecorder()
	h(rec, req)
	if rec.Code != http.StatusNotModified || rec.Body.Len() != 0 {
		t.Fatalf("con If-None-Match: stato %d, %d byte", rec.Code, rec.Body.Len())
	}
}
