package middleware

import (
	"encoding/json"
	"testing"

	"quintaedizione.api/internal/classi"
	"quintaedizione.api/internal/common"
	"quintaedizione.api/internal/common/tratto"
	"quintaedizione.api/internal/personaggi"
)

// Gli incantesimi dei tratti (25/11/2026): le chiavi che il Go serializza
// (da-tratti, fonte, senza-slot, filtro-incantesimi, sostituisce-incantesimi,
// consumo-risorsa della scelta, dal-livello degli incantesimi di sottoclasse)
// sono quelle dello schema, e lo schema respinge valori sbagliati. Un test
// solo positivo passerebbe anche con chiavi diverse, se lo schema non le
// vieta: per questo si controlla anche che ogni chiave sia tra le proprietà.
func TestIncantesimiDeiTrattiConformi(t *testing.T) {
	doc, _, err := LoadOpenAPISpec("Dnd_swagger_v1.yaml")
	if err != nil {
		t.Fatal(err)
	}
	comeMappa := func(v interface{}) map[string]interface{} {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		var x map[string]interface{}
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
	intero := func(n int) *int { return &n }

	// --- scheda: la sezione da-tratti e le voci con fonte e senza-slot
	scheda := doc.Components.Schemas["SchedaPersonaggio"].Value
	sezioneInc := scheda.Properties["incantesimi"].Value
	daTratti := sezioneInc.Properties["da-tratti"]
	if daTratti == nil {
		t.Fatal("lo schema della scheda non ha incantesimi.da-tratti")
	}
	voce := personaggi.IncantesimoScheda{ID: "passo-velato-dnd-2024", Nome: "Passo velato", Livello: 2, SemprePreparato: true,
		Fonte: "Elfo alto", SenzaSlot: "Passo velato (senza slot)"}
	sez := personaggi.IncantesimiFonteScheda{Fonte: personaggi.Origine{Tipo: "Specie", ID: "elfo-dnd-2024", Nome: "Elfo alto"},
		Caratteristica: "Saggezza", Modificatore: intero(2), ClasseDifficolta: intero(13), BonusAttacco: intero(5),
		Elenco: []personaggi.IncantesimoScheda{voce}}
	m := comeMappa(sez)
	if err := daTratti.Value.Items.Value.VisitJSON(m); err != nil {
		t.Errorf("sezione da-tratti rifiutata: %v", err)
	}
	for chiave := range m {
		if daTratti.Value.Items.Value.Properties[chiave] == nil {
			t.Errorf("da-tratti: la chiave %q del Go non è nello schema", chiave)
		}
	}
	schemaVoce := daTratti.Value.Items.Value.Properties["elenco"].Value.Items.Value
	for chiave := range comeMappa(voce) {
		if schemaVoce.Properties[chiave] == nil {
			t.Errorf("voce di incantesimo: la chiave %q del Go non è nello schema", chiave)
		}
	}
	if daTratti.Value.Items.Value.VisitJSON(testo(`{"fonte": {"tipo": "Specie", "nome": "x"}, "caratteristica": "Fortuna", "elenco": []}`)) == nil {
		t.Error("caratteristica «Fortuna» accettata in da-tratti")
	}
	if daTratti.Value.Items.Value.VisitJSON(testo(`{"fonte": {"tipo": "Specie", "nome": "x"}}`)) == nil {
		t.Error("sezione da-tratti senza elenco accettata")
	}

	// --- scelta: filtro, sostituzione, risorsa del lancio senza slot
	schemaScelta := doc.Components.Schemas["Scelta"].Value
	livello := int32(1)
	scelta := tratto.Scelta{Categoria: "Incantesimo", NumeroScelte: 1, SostituisceIncantesimi: true,
		FiltroIncantesimi: &tratto.FiltroIncantesimi{Livello: &livello, Classi: []string{"mago-dnd-2024"}},
		ConsumoRisorsa:    &common.ConsumoRisorsa{NomeRisorsa: ptr("Incantesimo di Iniziato alla magia (senza slot)")}}
	ms := comeMappa(scelta)
	if err := schemaScelta.VisitJSON(ms); err != nil {
		t.Errorf("scelta di un incantesimo rifiutata: %v", err)
	}
	for _, chiave := range []string{"filtro-incantesimi", "sostituisce-incantesimi", "consumo-risorsa"} {
		if _, ok := ms[chiave]; !ok {
			t.Errorf("il Go non serializza %q", chiave)
		}
		if schemaScelta.Properties[chiave] == nil {
			t.Errorf("la chiave %q non è nello schema Scelta", chiave)
		}
	}
	if schemaScelta.VisitJSON(testo(`{"categoria": "Incantesimo", "numero-scelte": 1, "consumo-risorsa": "una volta"}`)) == nil {
		t.Error("consumo-risorsa come testo accettato: è un ConsumoRisorsa")
	}

	// --- sottoclasse: dal-livello degli incantesimi sempre preparati
	schemaLivello := doc.Components.Schemas["ProprietaLivelloSottoclasse"].Value.AllOf[1].Value
	schemaRif := schemaLivello.Properties["incantesimi-di-sottoclasse"].Value.Items.Value
	dal := int32(5)
	mr := comeMappa(classi.IncantesimoRef{IDIncantesimo: "rinascita-dnd-2024", DalLivello: &dal})
	if err := schemaRif.VisitJSON(mr); err != nil {
		t.Errorf("incantesimo di sottoclasse con dal-livello rifiutato: %v", err)
	}
	for chiave := range mr {
		if schemaRif.Properties[chiave] == nil {
			t.Errorf("incantesimo di sottoclasse: la chiave %q del Go non è nello schema", chiave)
		}
	}
	if schemaRif.VisitJSON(testo(`{"id-incantesimo": "x", "dal-livello": 21}`)) == nil {
		t.Error("dal-livello 21 accettato (massimo 20)")
	}
}

func ptr(s string) *string { return &s }
