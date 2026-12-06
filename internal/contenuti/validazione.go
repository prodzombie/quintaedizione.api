package contenuti

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
)

// TipoRegistrato descrive un tipo di contenuto: lo schema dello swagger che
// i suoi dati devono rispettare e, se serve, un controllo in più che lo
// schema non può esprimere (es. i mostri di un incontro devono esistere).
type TipoRegistrato struct {
	// Schema: nome dello schema in components.schemas
	Schema string
	// Semantica: controllo aggiuntivo sui dati già conformi allo schema;
	// restituisce un messaggio per l'utente, o "" se va bene
	Semantica func(ctx context.Context, dati json.RawMessage) (string, error)
	// Normalizza: ciò che l'archivio aggiunge ai dati validi prima di
	// conservarli (es. gli identificativi interni di un mostro); id è
	// l'identificativo del contenuto. nil se il tipo si conserva così com'è
	Normalizza func(ctx context.Context, id string, dati json.RawMessage) (json.RawMessage, error)
}

// Registro è il Validatore dei contenuti: per ogni tipo, valida i dati
// contro lo schema dello swagger. Lo swagger resta l'unica definizione della
// forma di un contenuto.
type Registro struct {
	doc  *openapi3.T
	tipi map[string]TipoRegistrato
}

func NewRegistro(doc *openapi3.T) *Registro {
	return &Registro{doc: doc, tipi: map[string]TipoRegistrato{}}
}

// Registra aggiunge un tipo di contenuto.
func (r *Registro) Registra(tipo string, t TipoRegistrato) {
	r.tipi[tipo] = t
}

func (r *Registro) Valida(ctx context.Context, tipo string, dati json.RawMessage) error {
	t, ok := r.tipi[tipo]
	if !ok {
		return errRichiesta("tipo di contenuto non valido: %q", tipo)
	}
	ref := r.doc.Components.Schemas[t.Schema]
	if ref == nil || ref.Value == nil {
		return errRichiesta("schema del tipo %q non disponibile", tipo)
	}
	var valore interface{}
	if err := json.Unmarshal(dati, &valore); err != nil {
		return errRichiesta("dati non validi: %v", err)
	}
	if err := ref.Value.VisitJSON(valore); err != nil {
		return errRichiesta("dati non conformi allo schema %s: %s", t.Schema, strings.Join(ErroriSchema(err), "; "))
	}
	if t.Semantica != nil {
		messaggio, err := t.Semantica(ctx, dati)
		if err != nil {
			return err
		}
		if messaggio != "" {
			return errRichiesta("%s", messaggio)
		}
	}
	return nil
}

func (r *Registro) Normalizza(ctx context.Context, tipo, id string, dati json.RawMessage) (json.RawMessage, error) {
	if t, ok := r.tipi[tipo]; ok && t.Normalizza != nil {
		return t.Normalizza(ctx, id, dati)
	}
	return dati, nil
}
