package middleware

import (
	"encoding/json"
	"testing"
)

// L'equipaggiamento di partenza ha una forma sola per classi e background
// (esito 81): ogni opzione { oggetti, borsellino }. Le due forme di prima (un
// elenco di righe nelle classi, un importo da solo nell'opzione B dei
// background) non sono più conformi.
func TestEquipaggiamentoDiPartenzaUnaFormaSola(t *testing.T) {
	doc, _, err := LoadOpenAPISpec("Dnd_swagger_v1.yaml")
	if err != nil {
		t.Fatal(err)
	}
	schema := doc.Components.Schemas["EquipaggiamentoDiPartenza"]
	if schema == nil {
		t.Fatal("manca lo schema EquipaggiamentoDiPartenza")
	}
	valida := func(testo string) error {
		var v interface{}
		if err := json.Unmarshal([]byte(testo), &v); err != nil {
			t.Fatal(err)
		}
		return schema.Value.VisitJSON(v)
	}
	mo := `{"quantità": 50, "valuta": {"tipo-moneta": "mo", "valore-in-monete-oro": 50}}`
	if err := valida(`{"opzione-a": {"oggetti": [{"id-oggetto": "ascia-dnd-2024", "quantita": 2}], "borsellino": [` + mo + `]},
		"opzione-b": {"oggetti": [], "borsellino": [` + mo + `]}}`); err != nil {
		t.Errorf("forma comune rifiutata: %v", err)
	}
	for nome, vecchia := range map[string]string{
		"classe, elenco di righe":         `{"opzione-a": [{"id-oggetto": "ascia-dnd-2024", "quantita": 2}, {"quantita": 1, "borsellino": [` + mo + `]}]}`,
		"background, importo da solo":     `{"opzione-b": ` + mo + `}`,
		"riga del borsellino tra oggetti": `{"opzione-a": {"oggetti": [{"quantita": 1, "borsellino": [` + mo + `]}], "borsellino": []}}`,
	} {
		if valida(vecchia) == nil {
			t.Errorf("forma vecchia accettata: %s", nome)
		}
	}
}
