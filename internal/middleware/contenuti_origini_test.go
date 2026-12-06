package middleware

import (
	"encoding/json"
	"testing"
)

// Specie, background e talenti degli utenti (30/11/2026): il `dati` di un
// contenuto è un oneOf tra gli schemi dei tipi, quindi un documento di
// ciascun tipo nuovo deve corrispondere al suo schema e a nessun altro (con
// due corrispondenze il oneOf fallisce, anche per i tipi che c'erano già).
func TestContenutiSpecieBackgroundTalentoNelOneOf(t *testing.T) {
	doc, _, err := LoadOpenAPISpec("Dnd_swagger_v1.yaml")
	if err != nil {
		t.Fatal(err)
	}
	dati := doc.Components.Schemas["Contenuto"].Value.Properties["dati"].Value
	nomiSchemi := []string{}
	for _, r := range dati.OneOf {
		nomiSchemi = append(nomiSchemi, r.Ref)
	}
	leggi := func(s string) interface{} {
		var x interface{}
		if err := json.Unmarshal([]byte(s), &x); err != nil {
			t.Fatal(err)
		}
		return x
	}
	// quali schemi del oneOf accettano il documento
	accettano := func(x interface{}) []string {
		var out []string
		for _, r := range dati.OneOf {
			if r.Value.VisitJSON(x) == nil {
				out = append(out, r.Ref)
			}
		}
		return out
	}
	casi := map[string]string{
		"#/components/schemas/DatiSpecie": `{"nome": "Uomo lucertola", "tipo": "Umanoide", "taglia": "Media",
			"velocità": [{"tipo": "Corsa", "valore": 9, "unità-di-misura": "m"}, {"tipo": "Nuoto", "valore": 9, "unità-di-misura": "m"}],
			"tratti": [{"id": "cu-1-tratto-morso", "nome": "Morso", "descrizione": "Un colpo senz'armi con i denti.", "tipo-azione": "Nessuna"}],
			"lignaggio": [{"id": "cu-1-lignaggio-palude", "nome": "Palude", "tratti": [{"nome": "Respirare sott'acqua", "livello": 1}]}]}`,
		"#/components/schemas/DatiBackground": `{"nome": "Cuoco di bordo", "caratteristiche-associate": ["Costituzione", "Saggezza", "Destrezza"],
			"id-talento": "cu-abc", "competenza-abilità": [{"abilità": "Sopravvivenza", "competenza": true, "expertise": false}],
			"competenza-utensili": [{"id-utensile": "utensili-da-cuoco-dnd-2024"}]}`,
		"#/components/schemas/DatiTalento": `{"nome": "Mano ferma", "categoria": "Origine", "descrizione": "x",
			"benefici": [{"nome": "Precisione", "descrizione": "+1 ai tiri"}]}`,
	}
	for atteso, s := range casi {
		if a := accettano(leggi(s)); len(a) != 1 || a[0] != atteso {
			t.Errorf("%s: accettato da %v (atteso solo da %s)", atteso, a, atteso)
		}
		if err := dati.VisitJSON(leggi(s)); err != nil {
			t.Errorf("%s: il oneOf lo rifiuta: %v", atteso, err)
		}
	}
	// gli altri tipi restano accettati da uno solo (es. un habitat ha solo il nome)
	altri := map[string]string{
		"#/components/schemas/DatiHabitat": `{"nome": "Palude nebbiosa"}`,
	}
	for atteso, s := range altri {
		if a := accettano(leggi(s)); len(a) != 1 || a[0] != atteso {
			t.Errorf("%s: accettato da %v", atteso, a)
		}
	}
	negativi := map[string]string{
		"specie con una proprietà in più":   `{"nome": "x", "tipo": "Umanoide", "taglia": "Media", "velocità": [], "tratti": [], "colore": "verde"}`,
		"specie con una taglia sconosciuta": `{"nome": "x", "tipo": "Umanoide", "taglia": "Gigante", "velocità": [], "tratti": []}`,
		"talento senza categoria":           `{"nome": "x", "benefici": [], "ripetibile": true}`,
		"talento con categoria sconosciuta": `{"nome": "x", "categoria": "Speciale", "benefici": []}`,
		"background con un'abilità sbagliata": `{"nome": "x", "caratteristiche-associate": ["Forza"], "competenza-abilità": [{"abilità": "Cucinare"}]}`,
	}
	for nome, s := range negativi {
		if a := accettano(leggi(s)); len(a) != 0 {
			t.Errorf("%s accettato da %v", nome, a)
		}
	}
	if len(nomiSchemi) < 12 {
		t.Errorf("schemi nel oneOf: %v", nomiSchemi)
	}
}
