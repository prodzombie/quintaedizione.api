package middleware

import (
	"encoding/json"
	"testing"

	"quintaedizione.api/internal/linguaggi"
)

// Il tipo delle lingue (esito 86): ciò che il Go serializza è conforme allo
// schema Lingua, e un tipo che non è "standard" o "rara" non lo è.
func TestTipoLinguaConforme(t *testing.T) {
	doc, _, err := LoadOpenAPISpec("Dnd_swagger_v1.yaml")
	if err != nil {
		t.Fatal(err)
	}
	schema := doc.Components.Schemas["Lingua"]
	if schema == nil {
		t.Fatal("manca lo schema Lingua")
	}
	valida := func(v interface{}) error {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		var x interface{}
		if err := json.Unmarshal(b, &x); err != nil {
			t.Fatal(err)
		}
		return schema.Value.VisitJSON(x)
	}
	rara := "rara"
	if err := valida(linguaggi.Linguaggio{ID: "abissale-dnd-2024", Nome: "Abissale", Tipo: &rara, DocumentazioneRiferimento: "DND 2024", SpecieAssociate: []linguaggi.SpecieRef{}}); err != nil {
		t.Errorf("lingua del catalogo rifiutata: %v", err)
	}
	if err := valida(linguaggi.Linguaggio{ID: "x", Nome: "Lingua senza tipo", DocumentazioneRiferimento: "DND 2024", SpecieAssociate: []linguaggi.SpecieRef{}}); err != nil {
		t.Errorf("lingua senza tipo rifiutata: %v", err)
	}
	if valida(map[string]interface{}{"id": "x", "nome": "x", "tipo": "comune"}) == nil {
		t.Error("tipo «comune» accettato: lo schema ammette solo standard e rara")
	}
}
