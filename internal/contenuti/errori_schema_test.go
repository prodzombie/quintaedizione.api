package contenuti

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

const swaggerDiProva = `
openapi: 3.0.3
info: {title: prova, version: "1"}
paths: {}
components:
  schemas:
    Voce:
      type: object
      additionalProperties: false
      required: [nome, livello]
      properties:
        nome: {type: string, minLength: 1, maxLength: 5}
        livello: {type: integer, minimum: 0, maximum: 9}
        scuola: {type: string, enum: [Abiurazione, Invocazione]}
        classi: {type: array, minItems: 1, maxItems: 2, items: {type: string}}
        forma:
          oneOf:
            - $ref: '#/components/schemas/Cerchio'
            - $ref: '#/components/schemas/Quadrato'
          discriminator:
            propertyName: tipo
            mapping:
              cerchio: '#/components/schemas/Cerchio'
              quadrato: '#/components/schemas/Quadrato'
        misura:
          oneOf:
            - type: integer
            - type: string
              enum: [Tocco]
    Cerchio:
      type: object
      required: [tipo, raggio]
      properties:
        tipo: {type: string}
        raggio: {type: integer, minimum: 1}
    Quadrato:
      type: object
      required: [tipo, lato]
      properties:
        tipo: {type: string}
        lato: {type: integer}
    Estesa:
      allOf:
        - $ref: '#/components/schemas/Voce'
        - type: object
          required: [id]
          properties:
            id: {type: string}
`

func swaggerProva(t *testing.T) *openapi3.T {
	t.Helper()
	doc, err := openapi3.NewLoader().LoadFromData([]byte(swaggerDiProva))
	if err != nil {
		t.Fatalf("swagger di prova: %v", err)
	}
	return doc
}

func erroriDi(t *testing.T, doc *openapi3.T, schema, dati string) string {
	t.Helper()
	var valore interface{}
	if err := json.Unmarshal([]byte(dati), &valore); err != nil {
		t.Fatalf("dati di prova: %v", err)
	}
	err := doc.Components.Schemas[schema].Value.VisitJSON(valore, openapi3.MultiErrors())
	return strings.Join(ErroriSchema(err), "\n")
}

func TestErroriSchema_InItalianoConPercorso(t *testing.T) {
	doc := swaggerProva(t)
	casi := []struct {
		nome, schema, dati string
		attesi             []string
	}{
		{"obbligatoria", "Voce", `{"livello":1}`, []string{"nome: manca, è obbligatoria"}},
		{"non ammessa", "Voce", `{"nome":"a","livello":1,"altro":2}`, []string{`la proprietà "altro" non è ammessa`}},
		{"minimo e massimo", "Voce", `{"nome":"a","livello":12}`, []string{"livello: il valore deve essere al massimo 9"}},
		{"sotto il minimo", "Voce", `{"nome":"a","livello":-1}`, []string{"livello: il valore deve essere almeno 0"}},
		{"fuori elenco", "Voce", `{"nome":"a","livello":1,"scuola":"Cucina"}`, []string{"scuola: valore fuori elenco; ammessi: Abiurazione, Invocazione"}},
		{"testo vuoto e lungo", "Voce", `{"nome":"","livello":1}`, []string{"nome: il testo non può essere vuoto"}},
		{"testo lungo", "Voce", `{"nome":"abcdefgh","livello":1}`, []string{"nome: il testo può avere al massimo 5 caratteri"}},
		{"elenco vuoto", "Voce", `{"nome":"a","livello":1,"classi":[]}`, []string{"classi: l'elenco deve avere almeno una voce"}},
		{"elenco lungo", "Voce", `{"nome":"a","livello":1,"classi":["a","b","c"]}`, []string{"classi: l'elenco può avere al massimo 2 voci"}},
		{"tipo", "Voce", `{"nome":7,"livello":"x"}`, []string{"nome: il valore deve essere un testo", "livello: il valore deve essere un numero intero"}},
		{"voce di un elenco", "Voce", `{"nome":"a","livello":1,"classi":["a",3]}`, []string{"classi/1: il valore deve essere un testo"}},
		{"dentro la forma scelta dal discriminante", "Voce", `{"nome":"a","livello":1,"forma":{"tipo":"cerchio","raggio":0}}`,
			[]string{"forma/raggio: il valore deve essere almeno 1"}},
		{"forma senza discriminante", "Voce", `{"nome":"a","livello":1,"misura":"Lontano"}`,
			[]string{"misura: il valore non corrisponde a nessuna delle forme ammesse"}},
		{"allOf: gli errori di ogni parte", "Estesa", `{"nome":"a","livello":12}`,
			[]string{"livello: il valore deve essere al massimo 9", "id: manca, è obbligatoria"}},
	}
	for _, c := range casi {
		errori := erroriDi(t, doc, c.schema, c.dati)
		for _, atteso := range c.attesi {
			if !strings.Contains("\n"+errori+"\n", "\n"+atteso+"\n") {
				t.Errorf("%s: manca %q in:\n%s", c.nome, atteso, errori)
			}
		}
		for _, inglese := range []string{"must be", "missing", "doesn't match", "Schema:", "Error at"} {
			if strings.Contains(errori, inglese) {
				t.Errorf("%s: resta del testo non tradotto (%q):\n%s", c.nome, inglese, errori)
			}
		}
	}
	if errori := erroriDi(t, doc, "Voce", `{"nome":"a","livello":1}`); errori != "" {
		t.Errorf("documento valido con errori: %s", errori)
	}
}

func TestRegistro_ErroreInItalianoENormalizza(t *testing.T) {
	r := NewRegistro(swaggerProva(t))
	r.Registra("voce", TipoRegistrato{Schema: "Voce",
		Normalizza: func(_ context.Context, id string, dati json.RawMessage) (json.RawMessage, error) {
			return json.RawMessage(strings.Replace(string(dati), `"a"`, `"`+id+`"`, 1)), nil
		}})
	r.Registra("grezza", TipoRegistrato{Schema: "Voce"})

	err := r.Valida(context.Background(), "voce", json.RawMessage(`{"nome":"a","livello":12}`))
	if err == nil || !strings.Contains(err.Error(), "dati non conformi allo schema Voce: livello: il valore deve essere al massimo 9") {
		t.Errorf("errore del registro: %v", err)
	}
	dati := json.RawMessage(`{"nome":"a","livello":1}`)
	if out, err := r.Normalizza(context.Background(), "voce", "cu-1", dati); err != nil || string(out) != `{"nome":"cu-1","livello":1}` {
		t.Errorf("normalizzazione: %s, %v", out, err)
	}
	if out, err := r.Normalizza(context.Background(), "grezza", "cu-1", dati); err != nil || string(out) != string(dati) {
		t.Errorf("un tipo senza normalizzazione cambia i dati: %s, %v", out, err)
	}
}
