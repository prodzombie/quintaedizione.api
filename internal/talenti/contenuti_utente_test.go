package talenti

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

const talentoDiProva = `{"nome": "Mano ferma", "categoria": "Origine", "descrizione": "x", "ripetibile": false,
	"benefici": [{"nome": "Precisione", "descrizione": "+1", "scelte": [{"descrizione": "una caratteristica", "numero-scelte": 1, "categoria": "Caratteristica"}]}]}`

func TestValidaTalentoUtente(t *testing.T) {
	valida := ValidaTalentoUtente()
	if m, err := valida(context.Background(), json.RawMessage(talentoDiProva)); err != nil || m != "" {
		t.Fatalf("talento valido rifiutato: %q %v", m, err)
	}
	casi := map[string]string{
		`"documentazione-di-riferimento"`: strings.Replace(talentoDiProva, `{"nome"`, `{"documentazione-di-riferimento": "x", "nome"`, 1),
		"categoria":                       strings.Replace(talentoDiProva, `"Origine"`, `"Speciale"`, 1),
		"il nome":                         strings.Replace(talentoDiProva, `"Mano ferma"`, `" "`, 1),
		"beneficio senza nome":            strings.Replace(talentoDiProva, `"Precisione"`, `""`, 1),
		"non valido":                      strings.Replace(talentoDiProva, `"ripetibile": false`, `"ripetibile": false, "costo": 3`, 1),
	}
	for atteso, s := range casi {
		m, err := valida(context.Background(), json.RawMessage(s))
		if err != nil || !strings.Contains(m, atteso) {
			t.Errorf("atteso un messaggio con %q, avuto %q (%v)", atteso, m, err)
		}
	}
}

func TestAssegnaIdentificativiTalento(t *testing.T) {
	out, err := AssegnaIdentificativiTalento()(context.Background(), "cu-9", json.RawMessage(talentoDiProva))
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]interface{}
	_ = json.Unmarshal(out, &doc)
	b := doc["benefici"].([]interface{})[0].(map[string]interface{})
	if b["id"] != "cu-9-tratto-precisione" || b["tipo-di-sorgente"] != "Talento" ||
		b["scelte"].([]interface{})[0].(map[string]interface{})["id"] != "cu-9-tratto-precisione-scelta-1" {
		t.Errorf("beneficio: %v", b)
	}
}
