package specie

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

const specieDiProva = `{"nome": "Uomo lucertola", "tipo": "Umanoide", "taglia": "Media",
	"velocità": [{"tipo": "Corsa", "valore": 9, "unità-di-misura": "m"}],
	"tratti": [{"nome": "Morso", "descrizione": "x", "scelte": [{"descrizione": "un'abilità", "numero-scelte": 1, "categoria": "Abilità"}]},
		{"nome": "Morso", "descrizione": "doppione"}],
	"lignaggio": [{"nome": "Palude", "tratti": [{"nome": "Respirare sott'acqua", "livello": 3}]}, {"nome": "Deserto", "tratti": []}]}`

func TestValidaSpecieUtente(t *testing.T) {
	valida := ValidaSpecieUtente()
	if m, err := valida(context.Background(), json.RawMessage(specieDiProva)); err != nil || m != "" {
		t.Fatalf("specie valida rifiutata: %q %v", m, err)
	}
	casi := map[string]string{
		`"id"`:                     strings.Replace(specieDiProva, `{"nome": "Uomo`, `{"id": "x", "nome": "Uomo`, 1),
		`unknown field "colore"`:   strings.Replace(specieDiProva, `"tipo": "Umanoide"`, `"tipo": "Umanoide", "colore": "verde"`, 1),
		"taglia":                   strings.Replace(specieDiProva, `"Media"`, `"Gigante"`, 1),
		"velocità di corsa":        strings.Replace(specieDiProva, `"Corsa"`, `"Nuoto"`, 1),
		"tipo di creatura":         strings.Replace(specieDiProva, `"Umanoide"`, `""`, 1),
		"più di una volta":         strings.Replace(specieDiProva, `"Deserto"`, `"palude"`, 1),
		"tratto senza nome":        strings.Replace(specieDiProva, `"Respirare sott'acqua"`, `" "`, 1),
	}
	for atteso, s := range casi {
		m, err := valida(context.Background(), json.RawMessage(s))
		if err != nil || !strings.Contains(m, atteso) {
			t.Errorf("atteso un messaggio con %q, avuto %q (%v)", atteso, m, err)
		}
	}
}

func TestAssegnaIdentificativiSpecie(t *testing.T) {
	out, err := AssegnaIdentificativiSpecie()(context.Background(), "cu-1", json.RawMessage(specieDiProva))
	if err != nil {
		t.Fatal(err)
	}
	var s Specie
	if err := json.Unmarshal(out, &s); err != nil {
		t.Fatal(err)
	}
	if s.Tratti[0].ID != "cu-1-tratto-morso" || s.Tratti[1].ID != "cu-1-tratto-morso-2" {
		t.Errorf("id dei tratti: %s, %s", s.Tratti[0].ID, s.Tratti[1].ID)
	}
	var doc map[string]interface{}
	_ = json.Unmarshal(out, &doc)
	t0 := doc["tratti"].([]interface{})[0].(map[string]interface{})
	if t0["tipo-di-sorgente"] != "Specie" || t0["id-dettaglio-sorgente"] != "cu-1" ||
		t0["scelte"].([]interface{})[0].(map[string]interface{})["id"] != "cu-1-tratto-morso-scelta-1" {
		t.Errorf("sorgente e scelte: %v", t0)
	}
	if s.Lignaggio[0].ID != "cu-1-lignaggio-palude" || s.Lignaggio[1].ID != "cu-1-lignaggio-deserto" ||
		s.Lignaggio[0].Tratti[0].ID != "cu-1-lignaggio-palude-tratto-respirare-sottacqua" {
		t.Errorf("id dei lignaggi: %s, %s, %s", s.Lignaggio[0].ID, s.Lignaggio[1].ID, s.Lignaggio[0].Tratti[0].ID)
	}
	// rifatto sullo stesso documento: gli stessi id (il personaggio non li perde)
	di_nuovo, _ := AssegnaIdentificativiSpecie()(context.Background(), "cu-1", out)
	if string(di_nuovo) != string(out) {
		t.Errorf("gli id cambiano a un nuovo salvataggio")
	}
}
