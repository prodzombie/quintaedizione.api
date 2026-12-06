package mostri

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

// un kaiju di prova sul modello dell'Ōmukade antico del manuale
const kaijuDiProva = `{
	"nome": "Ōmukade antico", "taglia": "Gargantuesca", "tipo-creatura": "Folletto", "sotto-tipo": "Kaiju, Yokai",
	"classe-armatura": 21, "grado-sfida": 19, "bonus-competenza": 5,
	"attacchi": [{"nome": "Morso", "tipo-elemento": "attacco"}],
	"kaiju": {
		"soglia-del-caos": 30, "colpo-di-grazia": 50, "cd-identificazione": 13,
		"aree-vulnerabili": [
			{"id": "occhi-x", "nome": "Occhi", "punti-ferita": 60, "bersagliabile": true,
			 "soglie": [{"punti-ferita": 30, "effetto": "Un occhio è distrutto."}]},
			{"nome": "Ipercrescita", "punti-ferita": 30, "bersagliabile": true,
			 "tipi-di-danno-deviati": ["Acido", "Freddo", "Fuoco", "Fulmine", "Tuono"]},
			{"nome": "Ventre della bestia", "classe-armatura": 16, "punti-ferita": 40, "bersagliabile": false}
		],
		"comportamenti": [
			{"nome": "Furia", "innesco": "soglia-del-caos", "privilegi-acquisiti": ["Morso"], "aree-bersagliabili": ["Ventre della bestia"]},
			{"nome": "Accecato", "innesco": "area-sfruttata", "id-area": "occhi-x"},
			{"nome": "Agonia", "innesco": "agonia", "effetto": "Cade prono."}
		],
		"rantolo-di-morte": "La terra trema per miglia."
	}
}`

func TestKaijuRispettaLoSchema(t *testing.T) {
	doc, err := openapi3.NewLoader().LoadFromFile("../middleware/Dnd_swagger_v1.yaml")
	if err != nil {
		t.Fatalf("swagger: %v", err)
	}
	schema := doc.Components.Schemas["DatiMostro"].Value
	var v interface{}
	_ = json.Unmarshal([]byte(kaijuDiProva), &v)
	if err := schema.VisitJSON(v); err != nil {
		t.Fatalf("il kaiju di prova non rispetta DatiMostro: %v", err)
	}
	// prova negativa: un innesco che non esiste
	sbagliato := strings.Replace(kaijuDiProva, `"innesco": "agonia"`, `"innesco": "morte"`, 1)
	_ = json.Unmarshal([]byte(sbagliato), &v)
	if err := schema.VisitJSON(v); err == nil {
		t.Fatal("un innesco fuori elenco doveva essere rifiutato dallo schema")
	}
}

func TestValidaKaiju(t *testing.T) {
	valida := ValidaMostroUtente(nil)
	if msg, err := valida(context.Background(), json.RawMessage(kaijuDiProva)); err != nil || msg != "" {
		t.Fatalf("kaiju di prova rifiutato: %q %v", msg, err)
	}
	casi := map[string]struct{ da, a, atteso string }{
		"senza sottotipo":   {`"sotto-tipo": "Kaiju, Yokai"`, `"sotto-tipo": "Yokai"`, "sottotipo Kaiju"},
		"area inesistente":  {`"id-area": "occhi-x"`, `"id-area": "coda"`, "Accecato"},
		"area per nome":     {`"aree-bersagliabili": ["Ventre della bestia"]`, `"aree-bersagliabili": ["Pinne"]`, "Pinne"},
		"nomi ripetuti":     {`"nome": "Ipercrescita"`, `"nome": "occhi"`, "due aree"},
		"soglia oltre i PF": {`"punti-ferita": 30, "effetto"`, `"punti-ferita": 60, "effetto"`, "tra 1 e 59"},
		"campo sconosciuto": {`"rantolo-di-morte"`, `"rantolo"`, "unknown field"},
	}
	for nome, c := range casi {
		dati := strings.Replace(kaijuDiProva, c.da, c.a, 1)
		if dati == kaijuDiProva {
			t.Fatalf("%s: sostituzione non applicata", nome)
		}
		msg, err := valida(context.Background(), json.RawMessage(dati))
		if err != nil || !strings.Contains(msg, c.atteso) {
			t.Errorf("%s: messaggio %q, atteso che contenga %q (err %v)", nome, msg, c.atteso, err)
		}
	}
	// il sottotipo si riconosce come parola: "Kaijuforme" non è un kaiju
	for s, atteso := range map[string]bool{"Kaiju": true, "kaiju, yokai": true, "Yokai (Kaiju)": true, "Kaijuforme": false, "": false} {
		s := s
		if HaSottotipoKaiju(&s) != atteso {
			t.Errorf("HaSottotipoKaiju(%q) != %v", s, atteso)
		}
	}
}

func TestIdentificativiKaiju(t *testing.T) {
	m := assegnaJSON(t, kaijuDiProva)
	aree := a(m, "kaiju", "aree-vulnerabili").([]interface{})
	ids := []string{}
	for _, x := range aree {
		ids = append(ids, x.(map[string]interface{})["id"].(string))
	}
	if strings.Join(ids, ",") != "area-occhi,area-ipercrescita,area-ventre-della-bestia" {
		t.Fatalf("id delle aree: %v", ids)
	}
	if got := a(m, "kaiju", "comportamenti", 1, "id-area"); got != "area-occhi" {
		t.Errorf("id-area per id precedente: %v", got)
	}
	if got := a(m, "kaiju", "comportamenti", 0, "aree-bersagliabili", 0); got != "area-ventre-della-bestia" {
		t.Errorf("area per nome: %v", got)
	}
	if got := a(m, "kaiju", "comportamenti", 0, "id"); got != "comportamento-furia" {
		t.Errorf("id del comportamento: %v", got)
	}
}
