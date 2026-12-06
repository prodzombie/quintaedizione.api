package mostri

import (
	"context"
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"
)

func assegnaJSON(t *testing.T, dati string) map[string]interface{} {
	t.Helper()
	out, err := AssegnaIdentificativi()(context.Background(), "cu-prova", json.RawMessage(dati))
	if err != nil {
		t.Fatalf("AssegnaIdentificativi: %v", err)
	}
	var m map[string]interface{}
	if err := json.Unmarshal(out, &m); err != nil {
		t.Fatalf("risultato non leggibile: %v", err)
	}
	return m
}

func a(v interface{}, percorso ...interface{}) interface{} {
	for _, p := range percorso {
		switch chiave := p.(type) {
		case string:
			m, _ := v.(map[string]interface{})
			v = m[chiave]
		case int:
			e, _ := v.([]interface{})
			if chiave >= len(e) {
				return nil
			}
			v = e[chiave]
		}
	}
	return v
}

func TestAssegnaIdentificativi(t *testing.T) {
	m := assegnaJSON(t, `{
		"nome": "Drago di prova", "punti-ferita": 12345678901234567890,
		"attacchi": [
			{"nome": "Morso", "consumo-risorsa": {"nome-risorsa": "soffio "}},
			{"nome": "Morso", "id": "vecchio-atk"},
			{"nome": "Coda", "id": "qualcosa-dnd-2024-atk-coda-dnd-2024", "consumo-risorsa": {"nome-risorsa": "Inesistente", "id-risorsa": "x"}}
		],
		"risorse": [{"nome": "Soffio"}],
		"tratti": [{"nome": "Resistenza leggendaria", "id-dettaglio-sorgente": "drago-rosso-adulto-dnd-2024", "risorse": [{"nome": "Resistenza leggendaria"}]}],
		"azioni": [
			{"nome": "Multiattacco", "multiattacco": {
				"combinazioni": [{"attacchi": [
					{"nome": "morso", "numero": 2, "id-attacco": "sbagliato"},
					{"nome": "Colpo di coda", "id-attacco": "qualcosa-dnd-2024-atk-coda-dnd-2024"},
					{"nome": "Incantesimi"},
					{"nome": "Sconosciuto", "id-attacco": "non-esiste"}]}],
				"sostituzioni": [{"sostituito": "Morso", "sostituto": {"nome": "Coda"}}]}},
			{"nome": "Incantesimi", "id": "drago-azione-incantesimi", "consumo-risorsa": {"id-risorsa": "altrove"}}
		],
		"azioni-leggendarie": {"elenco-azioni": [
			{"tipo-elemento": "attacco", "nome": "Morso"},
			{"tipo-elemento": "incantesimo", "nome": "Palla di fuoco", "id": "palla-di-fuoco-dnd-2024"}]},
		"incantesimi": [{"id-incantesimo": "luce-dnd-2024", "id-fonte": "drago-azione-incantesimi"},
			{"id-incantesimo": "luce-dnd-2024", "id-fonte": "fuori-dal-mostro"}]
	}`)
	attesi := []struct {
		percorso []interface{}
		valore   interface{}
	}{
		{[]interface{}{"attacchi", 0, "id"}, "atk-morso"},
		{[]interface{}{"attacchi", 1, "id"}, "atk-morso-2"},
		{[]interface{}{"attacchi", 2, "id"}, "atk-coda"},
		{[]interface{}{"risorse", 0, "id"}, "risorsa-soffio"},
		{[]interface{}{"tratti", 0, "id"}, "tratto-resistenza-leggendaria"},
		{[]interface{}{"tratti", 0, "risorse", 0, "id"}, "risorsa-resistenza-leggendaria"},
		// la sorgente del tratto è il contenuto, non il mostro da cui è stato copiato
		{[]interface{}{"tratti", 0, "id-dettaglio-sorgente"}, "cu-prova"},
		{[]interface{}{"azioni", 0, "id"}, "azione-multiattacco"},
		{[]interface{}{"azioni", 1, "id"}, "azione-incantesimi"},
		// consumo per nome, senza riguardo a maiuscole e spazi
		{[]interface{}{"attacchi", 0, "consumo-risorsa", "id-risorsa"}, "risorsa-soffio"},
		// un nome che non corrisponde a niente: l'id non resta
		{[]interface{}{"attacchi", 2, "consumo-risorsa", "id-risorsa"}, nil},
		// senza nome e con un id che non porta a una risorsa del mostro
		{[]interface{}{"azioni", 1, "consumo-risorsa", "id-risorsa"}, "altrove"},
		// multiattacco: per nome (il primo dei due Morso), poi per l'id di prima, poi tra le azioni
		{[]interface{}{"azioni", 0, "multiattacco", "combinazioni", 0, "attacchi", 0, "id-attacco"}, "atk-morso"},
		{[]interface{}{"azioni", 0, "multiattacco", "combinazioni", 0, "attacchi", 1, "id-attacco"}, "atk-coda"},
		{[]interface{}{"azioni", 0, "multiattacco", "combinazioni", 0, "attacchi", 2, "id-attacco"}, "azione-incantesimi"},
		{[]interface{}{"azioni", 0, "multiattacco", "combinazioni", 0, "attacchi", 3, "id-attacco"}, nil},
		{[]interface{}{"azioni", 0, "multiattacco", "sostituzioni", 0, "sostituto", "id-attacco"}, "atk-coda"},
		// azioni leggendarie: attacchi sì, l'incantesimo tiene il suo id
		{[]interface{}{"azioni-leggendarie", "elenco-azioni", 0, "id"}, "atk-morso-3"},
		{[]interface{}{"azioni-leggendarie", "elenco-azioni", 1, "id"}, "palla-di-fuoco-dnd-2024"},
		{[]interface{}{"incantesimi", 0, "id-fonte"}, "azione-incantesimi"},
		{[]interface{}{"incantesimi", 1, "id-fonte"}, "fuori-dal-mostro"},
	}
	for _, c := range attesi {
		if v := a(m, c.percorso...); v != c.valore {
			t.Errorf("%v = %v, atteso %v", c.percorso, v, c.valore)
		}
	}
	// ciò che non è un id resta com'è, numeri grandi compresi
	testo, _ := AssegnaIdentificativi()(context.Background(), "cu-prova", json.RawMessage(`{"nome":"X","punti-ferita":12345678901234567890,"descrizione":"a<b & c"}`))
	if string(testo) != `{"descrizione":"a<b & c","nome":"X","punti-ferita":12345678901234567890}` {
		t.Errorf("documento senza voci cambiato: %s", testo)
	}
}

// Sul catalogo: gli id rigenerati dai nomi devono conservare ogni riferimento
// che la pipeline aveva risolto, e una seconda passata non deve cambiare nulla.
func TestAssegnaIdentificativi_SulCatalogo(t *testing.T) {
	percorso := os.Getenv("SEED_JSON")
	if percorso == "" {
		percorso = "../../db/seed/primary/conforme_swagger.json"
	}
	testo, err := os.ReadFile(percorso)
	if err != nil {
		t.Skipf("seed non disponibile: %v", err)
	}
	var seed struct {
		Mostri []json.RawMessage `json:"mostri"`
	}
	if err := json.Unmarshal(testo, &seed); err != nil {
		t.Fatalf("seed non leggibile: %v", err)
	}
	if len(seed.Mostri) == 0 {
		t.Skip("nessun mostro nel seed")
	}

	var conta func(n interface{}, chiave string) int
	conta = func(n interface{}, chiave string) int {
		tot := 0
		switch v := n.(type) {
		case map[string]interface{}:
			if s, _ := v[chiave].(string); s != "" {
				tot++
			}
			for _, f := range v {
				tot += conta(f, chiave)
			}
		case []interface{}:
			for _, f := range v {
				tot += conta(f, chiave)
			}
		}
		return tot
	}
	var interni func(n interface{}, out map[string]bool)
	interni = func(n interface{}, out map[string]bool) {
		switch v := n.(type) {
		case map[string]interface{}:
			if s, _ := v["id"].(string); s != "" {
				out[s] = true
			}
			for _, f := range v {
				interni(f, out)
			}
		case []interface{}:
			for _, f := range v {
				interni(f, out)
			}
		}
	}
	var pendenti func(n interface{}, ids map[string]bool, chiave string, out *[]string)
	pendenti = func(n interface{}, ids map[string]bool, chiave string, out *[]string) {
		switch v := n.(type) {
		case map[string]interface{}:
			if s, _ := v[chiave].(string); s != "" && !ids[s] {
				*out = append(*out, s)
			}
			for _, f := range v {
				pendenti(f, ids, chiave, out)
			}
		case []interface{}:
			for _, f := range v {
				pendenti(f, ids, chiave, out)
			}
		}
	}

	riferimenti := []string{"id-risorsa", "id-attacco", "id-fonte"}
	totali := map[string]int{}
	for _, grezzo := range seed.Mostri {
		var prima map[string]interface{}
		if err := json.Unmarshal(grezzo, &prima); err != nil {
			t.Fatalf("mostro non leggibile: %v", err)
		}
		nome, _ := prima["nome"].(string)
		dopo := assegnaJSON(t, string(grezzo))

		ids := map[string]bool{}
		for _, chiave := range []string{"attacchi", "azioni", "risorse", "tratti"} {
			interni(dopo[chiave], ids)
		}
		for id := range ids {
			if strings.Contains(id, "dnd-2024") {
				t.Errorf("%s: resta un id del catalogo: %s", nome, id)
				break
			}
		}
		for _, chiave := range riferimenti {
			n := conta(prima, chiave)
			totali[chiave] += n
			if m := conta(dopo, chiave); m != n {
				t.Errorf("%s: %s erano %d, sono %d", nome, chiave, n, m)
			}
			var rotti []string
			pendenti(dopo, ids, chiave, &rotti)
			if len(rotti) > 0 {
				t.Errorf("%s: %s che non portano a una voce del mostro: %v", nome, chiave, rotti)
			}
		}

		testo, _ := json.Marshal(dopo)
		if ancora := assegnaJSON(t, string(testo)); !reflect.DeepEqual(ancora, dopo) {
			t.Errorf("%s: la seconda passata cambia il mostro", nome)
		}
	}
	t.Logf("%d mostri; riferimenti conservati: %v", len(seed.Mostri), totali)
}
