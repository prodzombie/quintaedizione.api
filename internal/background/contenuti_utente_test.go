package background

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

const backgroundDiProva = `{"nome": "Cuoco di bordo", "caratteristiche-associate": ["Costituzione", "Saggezza", "Destrezza"],
	"id-talento": "cu-talento", "competenza-abilità": [{"abilità": "Sopravvivenza", "competenza": true, "expertise": false},
	{"abilità": "Intuizione", "competenza": true, "expertise": false}],
	"competenza-utensili": [{"id-utensile": "utensili-da-cuoco-dnd-2024"}],
	"equipaggiamento": {"opzione-a": {"oggetti": [{"id-oggetto": "padella-dnd-2024", "quantita": 1}, {"id-oggetto": "cu-coltello", "quantita": 1}], "borsellino": []},
		"opzione-b": {"oggetti": [], "borsellino": []}}}`

func riferimentiDiProva() Riferimenti {
	return Riferimenti{
		TalentoCatalogo: func(_ context.Context, id string) (bool, error) { return id == "alerta-dnd-2024", nil },
		OggettoCatalogo: func(_ context.Context, id string) (bool, error) {
			return id == "utensili-da-cuoco-dnd-2024" || id == "padella-dnd-2024", nil
		},
		ContenutoVisibile: func(_ context.Context, id, tipo string) (bool, error) {
			return (id == "cu-talento" && tipo == "talento") || (id == "cu-coltello" && tipo == "oggetto"), nil
		},
	}
}

func TestValidaBackgroundUtente(t *testing.T) {
	valida := ValidaBackgroundUtente(riferimentiDiProva())
	if m, err := valida(context.Background(), json.RawMessage(backgroundDiProva)); err != nil || m != "" {
		t.Fatalf("background valido rifiutato: %q %v", m, err)
	}
	casi := map[string]string{
		`"id"`:                                strings.Replace(backgroundDiProva, `{"nome"`, `{"id": "x", "nome"`, 1),
		`talento "cu-altro" non trovato`:      strings.Replace(backgroundDiProva, `"cu-talento"`, `"cu-altro"`, 1),
		`talento "alerta" non trovato`:        strings.Replace(backgroundDiProva, `"cu-talento"`, `"alerta"`, 1),
		"strumento":                           strings.Replace(backgroundDiProva, `"utensili-da-cuoco-dnd-2024"`, `"liuto-dnd-2024"`, 1),
		`oggetto "cu-coltello" non trovato`:   strings.Replace(backgroundDiProva, `"cu-talento"`, `"cu-talento"`, 1) + "",
		"Saggezza compare più di una volta":   strings.Replace(backgroundDiProva, `"Destrezza"`, `"Saggezza"`, 1),
		"Sopravvivenza compare più di una volta": strings.Replace(backgroundDiProva, `"Intuizione"`, `"Sopravvivenza"`, 1),
	}
	// un oggetto di un utente che chi salva non vede
	casi[`oggetto "cu-coltello" non trovato`] = backgroundDiProva
	rif := riferimentiDiProva()
	rif.ContenutoVisibile = func(_ context.Context, id, tipo string) (bool, error) { return id == "cu-talento" && tipo == "talento", nil }
	for atteso, s := range casi {
		v := valida
		if atteso == `oggetto "cu-coltello" non trovato` {
			v = ValidaBackgroundUtente(rif)
		}
		m, err := v(context.Background(), json.RawMessage(s))
		if err != nil || !strings.Contains(m, atteso) {
			t.Errorf("atteso un messaggio con %q, avuto %q (%v)", atteso, m, err)
		}
	}
}
