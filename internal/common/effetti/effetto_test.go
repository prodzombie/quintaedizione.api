package effetti

import (
	"encoding/json"
	"testing"
)

func TestEffettoSpell_UnmarshalJSON_Attacco(t *testing.T) {
	var e EffettoSpell
	err := json.Unmarshal([]byte(`{"tipo-effetto-spell":"attacco","tipo":"Melee","nome":"Raggio"}`), &e)
	if err != nil {
		t.Fatalf("UnmarshalJSON: %v", err)
	}
	attacco, ok := e.Concreto.(Attacco)
	if !ok {
		t.Fatalf("Concreto = %T, want Attacco", e.Concreto)
	}
	if attacco.Tipo != TipoAttaccoMelee {
		t.Errorf("Concreto.Tipo = %q, want %q", attacco.Tipo, TipoAttaccoMelee)
	}
}

func TestEffettoSpell_UnmarshalJSON_TiroSalvezza(t *testing.T) {
	var e EffettoSpell
	err := json.Unmarshal([]byte(`{"tipo-effetto-spell":"tiro-salvezza","tiro-salvezza":"Destrezza","successo":{},"fallimento":{}}`), &e)
	if err != nil {
		t.Fatalf("UnmarshalJSON: %v", err)
	}
	if _, ok := e.Concreto.(TiroSalvezzaEffetto); !ok {
		t.Fatalf("Concreto = %T, want TiroSalvezzaEffetto", e.Concreto)
	}
}

func TestEffettoSpell_UnmarshalJSON_Cura(t *testing.T) {
	var e EffettoSpell
	err := json.Unmarshal([]byte(`{"tipo-effetto-spell":"cura","numero-di-dadi":2,"tipo-di-dado":"d8"}`), &e)
	if err != nil {
		t.Fatalf("UnmarshalJSON: %v", err)
	}
	cura, ok := e.Concreto.(Cura)
	if !ok {
		t.Fatalf("Concreto = %T, want Cura", e.Concreto)
	}
	if cura.NumeroDiDadi == nil || *cura.NumeroDiDadi != 2 {
		t.Errorf("Concreto.NumeroDiDadi = %v, want 2", cura.NumeroDiDadi)
	}
}

func TestEffettoSpell_UnmarshalJSON_Effetto(t *testing.T) {
	var e EffettoSpell
	err := json.Unmarshal([]byte(`{"tipo-effetto-spell":"effetto"}`), &e)
	if err != nil {
		t.Fatalf("UnmarshalJSON: %v", err)
	}
	if _, ok := e.Concreto.(Effetto); !ok {
		t.Fatalf("Concreto = %T, want Effetto", e.Concreto)
	}
}

func TestEffettoSpell_UnmarshalJSON_TipoSconosciuto(t *testing.T) {
	var e EffettoSpell
	err := json.Unmarshal([]byte(`{"tipo-effetto-spell":"non-esiste"}`), &e)
	if err == nil {
		t.Fatal("attesa un errore per tipo-effetto-spell sconosciuto, nessuno ricevuto")
	}
}

func TestEffettoSpell_MarshalJSON_RoundTrip(t *testing.T) {
	nome := "Raggio"
	original := EffettoSpell{
		TipoEffettoSpell: "attacco",
		Concreto: Attacco{
			Nome: &nome,
			Tipo: TipoAttaccoMelee,
		},
	}

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("MarshalJSON: %v", err)
	}

	var roundTripped EffettoSpell
	if err := json.Unmarshal(data, &roundTripped); err != nil {
		t.Fatalf("UnmarshalJSON dopo round-trip: %v", err)
	}
	if roundTripped.TipoEffettoSpell != "attacco" {
		t.Fatalf("TipoEffettoSpell dopo round-trip = %q, want \"attacco\"", roundTripped.TipoEffettoSpell)
	}
	attacco, ok := roundTripped.Concreto.(Attacco)
	if !ok {
		t.Fatalf("Concreto dopo round-trip = %T, want Attacco", roundTripped.Concreto)
	}
	if attacco.Nome == nil || *attacco.Nome != "Raggio" {
		t.Errorf("Concreto.Nome dopo round-trip = %v, want \"Raggio\"", attacco.Nome)
	}
}

// TestEffettoAttaccoJSONB_UnmarshalJSON_Danno copre il caso "Tiro per
// colpire" (array di Danno), es. il morso di un mostro qualsiasi.
func TestEffettoAttaccoJSONB_UnmarshalJSON_Danno(t *testing.T) {
	var ea EffettoAttaccoJSONB
	err := json.Unmarshal([]byte(`[{"tipo-di-danno":[{"categoria":"Danno","tipo-di-danno":"Tagliente"}],"numero-di-dadi":2,"tipo-di-dado":"d6","caratteristica-associata":"Nessuna"}]`), &ea)
	if err != nil {
		t.Fatalf("UnmarshalJSON: %v", err)
	}
	if ea.TiroSalvezza != nil {
		t.Fatalf("TiroSalvezza = %+v, want nil", ea.TiroSalvezza)
	}
	if len(ea.Danni) != 1 || ea.Danni[0].NumeroDiDadi == nil || *ea.Danni[0].NumeroDiDadi != 2 {
		t.Fatalf("Danni = %+v, want 1 elemento con NumeroDiDadi=2", ea.Danni)
	}
}

// TestEffettoAttaccoJSONB_UnmarshalJSON_TiroSalvezza copre il caso "Tiro
// salvezza" (oggetto TiroSalvezzaEffetto), es. il soffio di un drago —
// bug reale trovato testando GET /rest/mostri/{id} su un drago: prima
// l'unmarshal falliva con "cannot unmarshal object into []effetti.Attacco"
// perché il tipo di scan era hardcoded ad array.
func TestEffettoAttaccoJSONB_UnmarshalJSON_TiroSalvezza(t *testing.T) {
	raw := `{"tiro-salvezza":"Destrezza","classe-difficoltà":21,"fallimento":{"descrizione":"59 (17d6) danni da fuoco.","effetto":[{"tipo-di-danno":[{"categoria":"Danno","tipo-di-danno":"Fuoco"}],"numero-di-dadi":17,"tipo-di-dado":"d6","caratteristica-associata":"Nessuna"}]},"successo":{"descrizione":"danni dimezzati.","effetto":[]}}`
	var ea EffettoAttaccoJSONB
	if err := json.Unmarshal([]byte(raw), &ea); err != nil {
		t.Fatalf("UnmarshalJSON: %v", err)
	}
	if ea.Danni != nil {
		t.Fatalf("Danni = %+v, want nil", ea.Danni)
	}
	if ea.TiroSalvezza == nil {
		t.Fatal("TiroSalvezza = nil, want non-nil")
	}
	if ea.TiroSalvezza.TiroSalvezza != "Destrezza" {
		t.Errorf("TiroSalvezza.TiroSalvezza = %q, want \"Destrezza\"", ea.TiroSalvezza.TiroSalvezza)
	}
	fallEffetto := ea.TiroSalvezza.Fallimento.Effetto
	if len(fallEffetto) != 1 || fallEffetto[0].Danno == nil {
		t.Fatalf("Fallimento.Effetto = %+v, want 1 elemento con Danno non-nil", fallEffetto)
	}
	if n := fallEffetto[0].Danno.NumeroDiDadi; n == nil || *n != 17 {
		t.Errorf("Fallimento.Effetto[0].Danno.NumeroDiDadi = %v, want 17", n)
	}

	// round-trip: deve tornare un oggetto, non un array
	data, err := json.Marshal(ea)
	if err != nil {
		t.Fatalf("MarshalJSON: %v", err)
	}
	if data[0] != '{' {
		t.Errorf("MarshalJSON dopo round-trip produce %q, want un oggetto JSON", string(data[:1]))
	}
}

// TestEffettoTSTipo_UnmarshalJSON_Danno copre la forma flat (senza chiave
// wrapper) dichiarata dallo swagger per SuccessoTiroSalvezza/
// FallimentoTiroSalvezza.effetto[].
func TestEffettoTSTipo_UnmarshalJSON_Danno(t *testing.T) {
	var et EffettoTSTipo
	err := json.Unmarshal([]byte(`{"tipo-di-danno":[{"categoria":"Danno","tipo-di-danno":"Fuoco"}],"numero-di-dadi":17,"tipo-di-dado":"d6","caratteristica-associata":"Nessuna"}`), &et)
	if err != nil {
		t.Fatalf("UnmarshalJSON: %v", err)
	}
	if et.Effetto != nil {
		t.Fatalf("Effetto = %+v, want nil", et.Effetto)
	}
	if et.Danno == nil || et.Danno.NumeroDiDadi == nil || *et.Danno.NumeroDiDadi != 17 {
		t.Fatalf("Danno = %+v, want NumeroDiDadi=17", et.Danno)
	}
}

func TestEffettoTSTipo_UnmarshalJSON_Effetto(t *testing.T) {
	var et EffettoTSTipo
	err := json.Unmarshal([]byte(`{"tipo-elemento":"effetto","nome":"Terrore"}`), &et)
	if err != nil {
		t.Fatalf("UnmarshalJSON: %v", err)
	}
	if et.Danno != nil {
		t.Fatalf("Danno = %+v, want nil", et.Danno)
	}
	if et.Effetto == nil {
		t.Fatal("Effetto = nil, want non-nil")
	}
}
