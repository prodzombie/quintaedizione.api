package middleware

import (
	"encoding/json"
	"testing"

	"quintaedizione.api/internal/personaggi"
)

// Gli attacchi della scheda (26/11/2026): arma con bonus, incantesimo a tiro
// salvezza senza bonus, incantesimo di un oggetto magico. Le chiavi del Go
// sono quelle dello schema, e lo schema respinge tipi e valori sbagliati.
func TestAttacchiSchedaConformi(t *testing.T) {
	doc, _, err := LoadOpenAPISpec("Dnd_swagger_v1.yaml")
	if err != nil {
		t.Fatal(err)
	}
	schema := doc.Components.Schemas["SchedaPersonaggio"].Value.Properties["attacchi"].Value.Items.Value
	comeMappa := func(v interface{}) map[string]interface{} {
		b, _ := json.Marshal(v)
		var x map[string]interface{}
		if err := json.Unmarshal(b, &x); err != nil {
			t.Fatal(err)
		}
		return x
	}
	cinque, quattordici, tre := 5, 14, 3
	casi := []personaggi.AttaccoScheda{
		{Nome: "Lancia", Tipo: "Arma", Bonus: &cinque, Danno: "1d6 +3 Perforante", Competente: true},
		{Nome: "Palla di fuoco", Tipo: "Incantesimo", Danno: "8d6 Fuoco", Competente: true, Fonte: "Mago", Livello: &tre, Gittata: "45 m",
			Uso: "slot di 3º livello", TiroSalvezza: &personaggi.TiroSalvezzaScheda{Caratteristica: "Destrezza", ClasseDifficolta: &quattordici, AlSuccesso: "Metà"}},
		{Nome: "Dardo incantato", Tipo: "Oggetto magico", Danno: "1d4 +1 Forza", Competente: true, Fonte: "Bacchetta", Uso: "1 carica", Note: "colpisce automaticamente"},
	}
	for _, a := range casi {
		m := comeMappa(a)
		if err := schema.VisitJSON(m); err != nil {
			t.Errorf("%s rifiutato: %v", a.Nome, err)
		}
		for chiave := range m {
			if schema.Properties[chiave] == nil {
				t.Errorf("%s: la chiave %q del Go non è nello schema", a.Nome, chiave)
			}
		}
	}
	ts := schema.Properties["tiro-salvezza"].Value
	for chiave := range comeMappa(*casi[1].TiroSalvezza) {
		if ts.Properties[chiave] == nil {
			t.Errorf("tiro-salvezza: la chiave %q del Go non è nello schema", chiave)
		}
	}
	negativi := map[string]string{
		"tipo sconosciuto":         `{"nome": "x", "danno": "1", "competente": true, "tipo": "Pozione"}`,
		"al-successo sconosciuto":  `{"nome": "x", "danno": "1", "competente": true, "tiro-salvezza": {"caratteristica": "Destrezza", "al-successo": "Tutti"}}`,
		"caratteristica sbagliata": `{"nome": "x", "danno": "1", "competente": true, "tiro-salvezza": {"caratteristica": "Fortuna"}}`,
		"livello 10":               `{"nome": "x", "danno": "1", "competente": true, "livello": 10}`,
	}
	for nome, s := range negativi {
		var x interface{}
		if err := json.Unmarshal([]byte(s), &x); err != nil {
			t.Fatal(err)
		}
		if schema.VisitJSON(x) == nil {
			t.Errorf("%s accettato", nome)
		}
	}
}
