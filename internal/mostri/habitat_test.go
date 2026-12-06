package mostri

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

// Gli habitat di un mostro: esistono (catalogo o habitat visibili), non si ripetono.
func TestValidaHabitatDelMostro(t *testing.T) {
	esistenti := map[string]bool{"habitat-foresta": true, "cu-bosco": true}
	valida := ValidaMostroUtente(func(_ context.Context, id string) (bool, error) { return esistenti[id], nil })
	mostro := func(habitat string) json.RawMessage {
		return json.RawMessage(`{"nome": "Lupo delle nebbie", "taglia": "Media", "tipo-creatura": "Bestia", "classe-armatura": 13, "habitat": ` + habitat + `}`)
	}
	if msg, err := valida(context.Background(), mostro(`[{"id-habitat": "habitat-foresta", "nome": "Foresta"}, {"id-habitat": "cu-bosco"}]`)); err != nil || msg != "" {
		t.Fatalf("habitat esistenti rifiutati: %q %v", msg, err)
	}
	for nome, c := range map[string]struct{ habitat, atteso string }{
		"inesistente": {`[{"id-habitat": "habitat-luna"}]`, `"habitat-luna" non esiste`},
		"ripetuto":    {`[{"id-habitat": "cu-bosco"}, {"id-habitat": "cu-bosco"}]`, "compare due volte"},
		"senza id":    {`[{"nome": "Foresta"}]`, "manca l'id"},
	} {
		msg, _ := valida(context.Background(), mostro(c.habitat))
		if !strings.Contains(msg, c.atteso) {
			t.Errorf("%s: messaggio %q, atteso %q", nome, msg, c.atteso)
		}
	}
}
