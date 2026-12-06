package middleware

import (
	"encoding/json"
	"testing"

	"quintaedizione.api/internal/common/tratto"
	"quintaedizione.api/internal/personaggi"
)

// I campi per la scheda da stampare (25/11/2026): ciò che il Go serializza
// (Tratto.sintesi, privilegi della scheda con sintesi e tipo di azione,
// posto degli oggetti) è conforme allo schema, e lo schema respinge valori
// e chiavi sbagliati.
func TestCampiSchedaDaStampareConformi(t *testing.T) {
	doc, _, err := LoadOpenAPISpec("Dnd_swagger_v1.yaml")
	if err != nil {
		t.Fatal(err)
	}
	comeJSON := func(v interface{}) interface{} {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		var x interface{}
		if err := json.Unmarshal(b, &x); err != nil {
			t.Fatal(err)
		}
		return x
	}
	testo := func(s string) interface{} {
		var x interface{}
		if err := json.Unmarshal([]byte(s), &x); err != nil {
			t.Fatal(err)
		}
		return x
	}
	schemaTratto := doc.Components.Schemas["Tratto"].Value
	sintesi := "Azione bonus: recuperi 1d10 PF."
	if err := schemaTratto.VisitJSON(comeJSON(tratto.Tratto{ID: "x", Nome: "Prova", Sintesi: &sintesi})); err != nil {
		t.Errorf("tratto con la sintesi rifiutato: %v", err)
	}
	lunga := make([]byte, 601)
	for i := range lunga {
		lunga[i] = 'a'
	}
	if schemaTratto.VisitJSON(map[string]interface{}{"id": "x", "nome": "x", "sintesi": string(lunga)}) == nil {
		t.Error("sintesi di 601 caratteri accettata (massimo 600)")
	}

	scheda := doc.Components.Schemas["SchedaPersonaggio"].Value
	privilegio := scheda.Properties["privilegi"].Value.Items.Value
	p := personaggi.PrivilegioScheda{Nome: "Concentrazione", Origine: personaggi.Origine{Tipo: "Classe", Nome: "Monaco"}, Sintesi: sintesi, TipoAzione: "Azione Bonus"}
	if err := privilegio.VisitJSON(comeJSON(p)); err != nil {
		t.Errorf("privilegio della scheda rifiutato: %v", err)
	}
	if privilegio.VisitJSON(testo(`{"nome": "x", "origine": {"tipo": "Classe", "nome": "x"}, "strutturato": false, "tipo-azione": "Nessuna"}`)) == nil {
		t.Error("tipo-azione «Nessuna» accettato nella scheda: va omesso")
	}

	oggetto := scheda.Properties["equipaggiamento"].Value.Items.Value
	if err := oggetto.VisitJSON(comeJSON(personaggi.OggettoScheda{ID: "lancia", Nome: "Lancia", Quantita: 1, Equipaggiato: true, Posto: "mani"})); err != nil {
		t.Errorf("oggetto con il posto rifiutato: %v", err)
	}
	if oggetto.VisitJSON(testo(`{"id": "x", "nome": "x", "quantità": 1, "equipaggiato": true, "in-sintonia": false, "posto": "piedi"}`)) == nil {
		t.Error("posto «piedi» accettato: lo schema ha mani, cintura, corpo, testa, collo, altro")
	}
}
