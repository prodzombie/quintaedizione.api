package mostri

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

// un mostro a due fasi sul modello dell'onryō con la forma di drago: la fase
// 2 ha un suo attacco che consuma la risorsa della fase 1 (Soffio) e uno che
// consuma una risorsa propria (Ruggito)
const mostroAFasi = `{
	"nome": "Onryō di prova", "taglia": "Media", "tipo-creatura": "Non Morto", "classe-armatura": 15,
	"punti-ferita": 120, "grado-sfida": 9,
	"attacchi": [{"nome": "Tocco gelido", "tipo-elemento": "attacco"}],
	"risorse": [{"nome": "Soffio", "valore-massimo": 1}],
	"fasi": [
		{"nome": "Forma di drago", "innesco": {"tipo": "pf-zero"}, "classe-armatura": 18, "punti-ferita": 200,
		 "tratti": [{"nome": "Volo del drago", "descrizione": "Vola."}],
		 "attacchi": [
			{"nome": "Soffio di spettri", "tipo-elemento": "attacco", "consumo-risorsa": {"nome-risorsa": "Soffio"}},
			{"nome": "Ruggito", "tipo-elemento": "attacco", "consumo-risorsa": {"nome-risorsa": "Ruggito"}}
		 ],
		 "risorse": [{"nome": "Ruggito", "valore-massimo": 2}]},
		{"nome": "Ultimo respiro", "innesco": {"tipo": "pf-sotto-soglia", "soglia": 40}, "punti-ferita": 60}
	]
}`

func TestFasiRispettanoLoSchema(t *testing.T) {
	doc, err := openapi3.NewLoader().LoadFromFile("../middleware/Dnd_swagger_v1.yaml")
	if err != nil {
		t.Fatalf("swagger: %v", err)
	}
	schema := doc.Components.Schemas["DatiMostro"].Value
	var v interface{}
	_ = json.Unmarshal([]byte(mostroAFasi), &v)
	if err := schema.VisitJSON(v); err != nil {
		t.Fatalf("il mostro a fasi non rispetta DatiMostro: %v", err)
	}
	// prove negative: un innesco fuori elenco, un campo che la fase non ha
	for nome, sbagliato := range map[string]string{
		"innesco":        strings.Replace(mostroAFasi, `"tipo": "pf-zero"`, `"tipo": "morte"`, 1),
		"campo estraneo": strings.Replace(mostroAFasi, `"classe-armatura": 18`, `"classe-armatura": 18, "taglia": "Enorme"`, 1),
	} {
		_ = json.Unmarshal([]byte(sbagliato), &v)
		if err := schema.VisitJSON(v); err == nil {
			t.Errorf("%s: doveva essere rifiutato dallo schema", nome)
		}
	}
}

func TestValidaFasi(t *testing.T) {
	valida := ValidaMostroUtente(nil)
	if msg, err := valida(context.Background(), json.RawMessage(mostroAFasi)); err != nil || msg != "" {
		t.Fatalf("mostro a fasi rifiutato: %q %v", msg, err)
	}
	casi := map[string]struct{ da, a, atteso string }{
		"nomi ripetuti":             {`"nome": "Ultimo respiro"`, `"nome": "forma di DRAGO"`, "due fasi"},
		"PF mancanti":               {`, "punti-ferita": 60}`, `}`, "indica i punti ferita della fase"},
		"senza nome":                {`"nome": "Ultimo respiro"`, `"nome": " "`, "fase 3 deve avere un nome"},
		"soglia mancante":           {`"soglia": 40`, `"descrizione": "a metà"`, "indica la soglia"},
		"soglia oltre i PF":         {`"soglia": 40`, `"soglia": 200`, "sotto i punti ferita della fase precedente (200)"},
		"comportamento senza kaiju": {`"tipo": "pf-zero"`, `"tipo": "comportamento-kaiju", "id-comportamento": "Furia"`, "non ha il blocco kaiju"},
		"PF a zero":                 {`"punti-ferita": 200,`, `"punti-ferita": 0,`, "almeno 1 punto ferita"},
	}
	for nome, c := range casi {
		dati := strings.Replace(mostroAFasi, c.da, c.a, 1)
		if dati == mostroAFasi {
			t.Fatalf("%s: sostituzione non applicata", nome)
		}
		msg, err := valida(context.Background(), json.RawMessage(dati))
		if err != nil || !strings.Contains(msg, c.atteso) {
			t.Errorf("%s: messaggio %q, atteso che contenga %q (err %v)", nome, msg, c.atteso, err)
		}
	}
	// kaiju: la fase comincia con un comportamento (per nome o per id), non con i PF
	conFase := strings.Replace(kaijuDiProva, `"rantolo-di-morte": "La terra trema per miglia."
	}`, `"rantolo-di-morte": "La terra trema per miglia."
	},
	"fasi": [{"nome": "Risveglio", "innesco": {"tipo": "comportamento-kaiju", "id-comportamento": "Furia"}, "classe-armatura": 23}]`, 1)
	if conFase == kaijuDiProva {
		t.Fatal("kaiju: sostituzione non applicata")
	}
	if msg, _ := valida(context.Background(), json.RawMessage(conFase)); msg != "" {
		t.Errorf("kaiju con la fase legata alla furia rifiutato: %q", msg)
	}
	for nome, c := range map[string]struct{ da, a, atteso string }{
		"comportamento inesistente": {`"id-comportamento": "Furia"`, `"id-comportamento": "Sonno"`, "non ha (\"Sonno\")"},
		"PF di un kaiju":            {`"tipo": "comportamento-kaiju", "id-comportamento": "Furia"`, `"tipo": "pf-zero"`, "un kaiju non ha punti ferita"},
	} {
		msg, _ := valida(context.Background(), json.RawMessage(strings.Replace(conFase, c.da, c.a, 1)))
		if !strings.Contains(msg, c.atteso) {
			t.Errorf("kaiju, %s: messaggio %q, atteso che contenga %q", nome, msg, c.atteso)
		}
	}
	// gli id: fase dal nome, comportamento dal nome
	out, err := AssegnaIdentificativi()(context.Background(), "cu-k", json.RawMessage(conFase))
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]interface{}
	_ = json.Unmarshal(out, &m)
	if got := a(m, "fasi", 0, "innesco", "id-comportamento"); got != "comportamento-furia" {
		t.Errorf("comportamento della fase: %v", got)
	}
}

func TestAssegnaIdentificativiFasi(t *testing.T) {
	m := assegnaJSON(t, mostroAFasi)
	controlli := map[string][2]interface{}{
		"id della fase":                  {a(m, "fasi", 0, "id"), "fase-forma-di-drago"},
		"id della seconda fase":          {a(m, "fasi", 1, "id"), "fase-ultimo-respiro"},
		"attacco della fase":             {a(m, "fasi", 0, "attacchi", 0, "id"), "atk-soffio-di-spettri"},
		"tratto della fase":              {a(m, "fasi", 0, "tratti", 0, "id"), "tratto-volo-del-drago"},
		"risorsa della fase 1 ereditata": {a(m, "fasi", 0, "attacchi", 0, "consumo-risorsa", "id-risorsa"), "risorsa-soffio"},
		"risorsa propria della fase":     {a(m, "fasi", 0, "attacchi", 1, "consumo-risorsa", "id-risorsa"), "risorsa-ruggito"},
		"attacco della fase 1 intatto":   {a(m, "attacchi", 0, "id"), "atk-tocco-gelido"},
		"tratto della fase con la fonte": {a(m, "fasi", 0, "tratti", 0, "id-dettaglio-sorgente"), "cu-prova"},
	}
	for nome, c := range controlli {
		if c[0] != c[1] {
			t.Errorf("%s: %v, atteso %v", nome, c[0], c[1])
		}
	}
}
