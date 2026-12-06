package middleware

import (
	"encoding/json"
	"testing"

	"quintaedizione.api/internal/mostri"
	"quintaedizione.api/internal/personaggi"
)

// I dadi strutturati (esito 85): ciò che il Go serializza è conforme allo
// schema, e lo schema respinge chiavi diverse (altrimenti "0 violazioni" nel
// log non direbbe niente).
func TestDadiStrutturatiConformi(t *testing.T) {
	doc, _, err := LoadOpenAPISpec("Dnd_swagger_v1.yaml")
	if err != nil {
		t.Fatal(err)
	}
	scheda := doc.Components.Schemas["SchedaPersonaggio"]
	if scheda == nil || scheda.Value.Properties["punti-ferita"] == nil {
		t.Fatal("manca SchedaPersonaggio.punti-ferita")
	}
	pfScheda := scheda.Value.Properties["punti-ferita"].Value
	dadiMostro := doc.Components.Schemas["DadiPuntiFerita"]
	if dadiMostro == nil {
		t.Fatal("manca lo schema DadiPuntiFerita")
	}
	comeJSON := func(v interface{}) interface{} {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		var out interface{}
		if err := json.Unmarshal(b, &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	testo := func(s string) interface{} {
		var out interface{}
		if err := json.Unmarshal([]byte(s), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}

	pf := personaggi.PuntiFeritaScheda{Massimi: 48, DadiVita: "3d10 + 2d6 + 1d10", Metodo: "fissi", Dettaglio: "x", PerLivello: 2,
		TipoDadoPrimoLivello: "d10", DadiVitaPerTipo: []personaggi.DadiVitaTipo{{TipoDiDado: "d10", NumeroDiDadi: 4, Classi: []string{"Guerriero", "Paladino"}}}}
	if err := pfScheda.VisitJSON(comeJSON(pf)); err != nil {
		t.Errorf("punti ferita della scheda rifiutati: %v", err)
	}
	if err := dadiMostro.Value.VisitJSON(comeJSON(mostri.DadiDaFormula("7d10 + 14"))); err != nil {
		t.Errorf("dadi del mostro rifiutati: %v", err)
	}
	for nome, sbagliato := range map[string]string{
		"chiave del dado diversa":   `{"numero-di-dadi": 7, "tipo-dado": "d10", "bonus": 14}`,
		"dado che lo schema non ha": `{"numero-di-dadi": 7, "tipo-di-dado": "d7", "bonus": 14}`,
		"senza il numero dei dadi":  `{"tipo-di-dado": "d10", "bonus": 14}`,
	} {
		if dadiMostro.Value.VisitJSON(testo(sbagliato)) == nil {
			t.Errorf("dadi del mostro accettati: %s", nome)
		}
	}
	senzaPerTipo := `{"massimi": 48, "dadi-vita": "6d10", "per-livello": 2, "bonus-fisso": 0, "tipo-dado-primo-livello": "d10", "metodo": "fissi", "dettaglio": "x"}`
	conChiaveDiversa := `{"massimi": 48, "dadi-vita": "6d10", "per-livello": 2, "bonus-fisso": 0, "tipo-dado-primo-livello": "d10", "metodo": "fissi", "dettaglio": "x",
		"dadi-vita-per-tipo": [{"tipo": "d10", "numero-di-dadi": 6, "classi": ["Guerriero"]}]}`
	for nome, sbagliato := range map[string]string{"senza dadi-vita-per-tipo": senzaPerTipo, "voce con una chiave diversa": conChiaveDiversa} {
		if pfScheda.VisitJSON(testo(sbagliato)) == nil {
			t.Errorf("punti ferita della scheda accettati: %s", nome)
		}
	}
}
