package habitat

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

const habitatDiProva = `{"nome": "Bosco delle nebbie", "descrizione": "Un bosco sempre avvolto dalla foschia.",
	"profilo": {"velocità": ["Arrampicata"], "sensi": ["Vista cieca"], "tipi-di-danno": ["Freddo"], "condizioni": ["Accecato"], "tipi-creatura": ["Folletto", "Non Morto"]}}`

func TestHabitatRispettaLoSchema(t *testing.T) {
	doc, err := openapi3.NewLoader().LoadFromFile("../middleware/Dnd_swagger_v1.yaml")
	if err != nil {
		t.Fatal(err)
	}
	schema := doc.Components.Schemas["DatiHabitat"].Value
	var v interface{}
	_ = json.Unmarshal([]byte(habitatDiProva), &v)
	if err := schema.VisitJSON(v); err != nil {
		t.Fatalf("habitat di prova: %v", err)
	}
	for nome, sbagliato := range map[string]string{
		"velocità fuori elenco": strings.Replace(habitatDiProva, `"Arrampicata"`, `"Teletrasporto"`, 1),
		"danno fuori elenco":    strings.Replace(habitatDiProva, `"Freddo"`, `"Gelo"`, 1),
		"tipo fuori elenco":     strings.Replace(habitatDiProva, `"Folletto"`, `"Fata"`, 1),
	} {
		_ = json.Unmarshal([]byte(sbagliato), &v)
		if schema.VisitJSON(v) == nil {
			t.Errorf("%s: doveva essere rifiutato", nome)
		}
	}
}

func TestValidaHabitatUtente(t *testing.T) {
	valida := ValidaHabitatUtente()
	if msg, err := valida(context.Background(), json.RawMessage(habitatDiProva)); err != nil || msg != "" {
		t.Fatalf("habitat di prova rifiutato: %q %v", msg, err)
	}
	for nome, c := range map[string]struct{ da, a, atteso string }{
		"senza nome":   {`"nome": "Bosco delle nebbie"`, `"nome": " "`, "nome è obbligatorio"},
		"campo in più": {`"descrizione"`, `"id": "x", "descrizione"`, "unknown field"},
		"doppione":     {`["Folletto", "Non Morto"]`, `["Folletto", "folletto"]`, "compare due volte"},
	} {
		msg, _ := valida(context.Background(), json.RawMessage(strings.Replace(habitatDiProva, c.da, c.a, 1)))
		if !strings.Contains(msg, c.atteso) {
			t.Errorf("%s: messaggio %q, atteso %q", nome, msg, c.atteso)
		}
	}
}
