package mostri

import (
	"context"
	"encoding/json"
	"testing"
)

func TestDadiDaFormula(t *testing.T) {
	casi := map[string]*DadiPuntiFerita{
		"7d10 + 14": {NumeroDiDadi: 7, TipoDiDado: "d10", Bonus: 14},
		"20d10":     {NumeroDiDadi: 20, TipoDiDado: "d10"},
		"1d4 − 1":   {NumeroDiDadi: 1, TipoDiDado: "d4", Bonus: -1},
		" 3d6-3 ":   {NumeroDiDadi: 3, TipoDiDado: "d6", Bonus: -3},
		"8d8 – 8":   {NumeroDiDadi: 8, TipoDiDado: "d8", Bonus: -8},
		"50 + 10 per ogni livello di incantesimo sopra il 5º": nil,
		"metà dei PF massimi del suo invocatore":              nil,
		"3d7 + 1": nil, // non è un dado dello schema
		"0d8":     nil,
		"":        nil,
	}
	for formula, atteso := range casi {
		got := DadiDaFormula(formula)
		if (got == nil) != (atteso == nil) || (got != nil && *got != *atteso) {
			t.Errorf("%q: %+v, atteso %+v", formula, got, atteso)
		}
	}
}

func TestDadiNelContenuto(t *testing.T) {
	norm := AssegnaIdentificativi()
	leggi := func(dati string) map[string]interface{} {
		out, err := norm(context.Background(), "cu-x", json.RawMessage(dati))
		if err != nil {
			t.Fatal(err)
		}
		var m map[string]interface{}
		if err := json.Unmarshal(out, &m); err != nil {
			t.Fatal(err)
		}
		return m
	}
	// quello inviato non conta: si ricalcola dalla formula
	m := leggi(`{"nome":"x","punti-ferita":22,"punti-ferita-formula":"4d8 + 4","dadi-punti-ferita":{"numero-di-dadi":1,"tipo-di-dado":"d4","bonus":0}}`)
	d, _ := m["dadi-punti-ferita"].(map[string]interface{})
	if d == nil || d["numero-di-dadi"] != float64(4) || d["tipo-di-dado"] != "d8" || d["bonus"] != float64(4) {
		t.Errorf("dadi: %v", m["dadi-punti-ferita"])
	}
	// formula descrittiva o assente: niente dadi
	m = leggi(`{"nome":"x","punti-ferita":30,"punti-ferita-formula":"30 + 10 per livello","dadi-punti-ferita":{"numero-di-dadi":1,"tipo-di-dado":"d4","bonus":0}}`)
	if _, c := m["dadi-punti-ferita"]; c {
		t.Errorf("dadi con una formula descrittiva: %v", m["dadi-punti-ferita"])
	}
}
