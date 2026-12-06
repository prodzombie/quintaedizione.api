package mostri

import (
	"encoding/json"
	"testing"

	"quintaedizione.api/internal/common"
	"quintaedizione.api/internal/common/effetti"
	"quintaedizione.api/internal/incantesimi"
)

func TestElementoAzioneLeggendaria_UnmarshalJSON_Attacco(t *testing.T) {
	var e ElementoAzioneLeggendaria
	err := json.Unmarshal([]byte(`{"tipo-elemento":"attacco","tipo":"Melee","nome":"Morso"}`), &e)
	if err != nil {
		t.Fatalf("UnmarshalJSON: %v", err)
	}
	if e.TipoElemento != common.TipoElementoAttacco {
		t.Fatalf("TipoElemento = %q, want %q", e.TipoElemento, common.TipoElementoAttacco)
	}
	attacco, ok := e.Concreto.(effetti.Attacco)
	if !ok {
		t.Fatalf("Concreto = %T, want effetti.Attacco", e.Concreto)
	}
	if attacco.Tipo != effetti.TipoAttaccoMelee {
		t.Errorf("Concreto.Tipo = %q, want %q", attacco.Tipo, effetti.TipoAttaccoMelee)
	}
}

func TestElementoAzioneLeggendaria_UnmarshalJSON_Azione(t *testing.T) {
	var e ElementoAzioneLeggendaria
	err := json.Unmarshal([]byte(`{"tipo-elemento":"azione","id":"a1","nome":"Morso rapido"}`), &e)
	if err != nil {
		t.Fatalf("UnmarshalJSON: %v", err)
	}
	azione, ok := e.Concreto.(Azione)
	if !ok {
		t.Fatalf("Concreto = %T, want Azione", e.Concreto)
	}
	if azione.Nome != "Morso rapido" {
		t.Errorf("Concreto.Nome = %q, want %q", azione.Nome, "Morso rapido")
	}
}

func TestElementoAzioneLeggendaria_UnmarshalJSON_Effetto(t *testing.T) {
	var e ElementoAzioneLeggendaria
	err := json.Unmarshal([]byte(`{"tipo-elemento":"effetto"}`), &e)
	if err != nil {
		t.Fatalf("UnmarshalJSON: %v", err)
	}
	if _, ok := e.Concreto.(effetti.Effetto); !ok {
		t.Fatalf("Concreto = %T, want effetti.Effetto", e.Concreto)
	}
}

func TestElementoAzioneLeggendaria_UnmarshalJSON_Cura(t *testing.T) {
	var e ElementoAzioneLeggendaria
	err := json.Unmarshal([]byte(`{"tipo-elemento":"cura","numero-di-dadi":2,"tipo-di-dado":"d6"}`), &e)
	if err != nil {
		t.Fatalf("UnmarshalJSON: %v", err)
	}
	cura, ok := e.Concreto.(effetti.Cura)
	if !ok {
		t.Fatalf("Concreto = %T, want effetti.Cura", e.Concreto)
	}
	if cura.NumeroDiDadi == nil || *cura.NumeroDiDadi != 2 {
		t.Errorf("Concreto.NumeroDiDadi = %v, want 2", cura.NumeroDiDadi)
	}
}

func TestElementoAzioneLeggendaria_UnmarshalJSON_Incantesimo(t *testing.T) {
	var e ElementoAzioneLeggendaria
	err := json.Unmarshal([]byte(`{"tipo-elemento":"incantesimo","nome":"Palla di fuoco"}`), &e)
	if err != nil {
		t.Fatalf("UnmarshalJSON: %v", err)
	}
	inc, ok := e.Concreto.(incantesimi.Incantesimo)
	if !ok {
		t.Fatalf("Concreto = %T, want incantesimi.Incantesimo", e.Concreto)
	}
	if inc.Nome != "Palla di fuoco" {
		t.Errorf("Concreto.Nome = %q, want %q", inc.Nome, "Palla di fuoco")
	}
}

func TestElementoAzioneLeggendaria_UnmarshalJSON_TipoSconosciuto(t *testing.T) {
	var e ElementoAzioneLeggendaria
	err := json.Unmarshal([]byte(`{"tipo-elemento":"non-esiste"}`), &e)
	if err == nil {
		t.Fatal("attesa un errore per tipo-elemento sconosciuto, nessuno ricevuto")
	}
}

func TestElementoAzioneLeggendaria_MarshalJSON_RoundTrip(t *testing.T) {
	original := ElementoAzioneLeggendaria{
		TipoElemento: common.TipoElementoAttacco,
		Concreto: effetti.Attacco{
			Nome: strPtr("Morso"),
			Tipo: effetti.TipoAttaccoMelee,
		},
	}

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("MarshalJSON: %v", err)
	}

	var roundTripped ElementoAzioneLeggendaria
	if err := json.Unmarshal(data, &roundTripped); err != nil {
		t.Fatalf("UnmarshalJSON dopo round-trip: %v", err)
	}
	if roundTripped.TipoElemento != common.TipoElementoAttacco {
		t.Fatalf("TipoElemento dopo round-trip = %q, want %q", roundTripped.TipoElemento, common.TipoElementoAttacco)
	}
	attacco, ok := roundTripped.Concreto.(effetti.Attacco)
	if !ok {
		t.Fatalf("Concreto dopo round-trip = %T, want effetti.Attacco", roundTripped.Concreto)
	}
	if attacco.Nome == nil || *attacco.Nome != "Morso" {
		t.Errorf("Concreto.Nome dopo round-trip = %v, want \"Morso\"", attacco.Nome)
	}
}

func strPtr(s string) *string { return &s }
