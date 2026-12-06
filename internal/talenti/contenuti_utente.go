package talenti

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"quintaedizione.api/internal/common/tratto"
)

// Talenti creati dagli utenti: il tipo di contenuto "talento" dell'archivio
// (schema DatiTalento dello swagger), con i controlli che lo schema non può
// esprimere e gli identificativi dei benefici.

// TipoContenuto: contenuti con lo schema DatiTalento
const TipoContenuto = "talento"

// ValidaTalentoUtente controlla un talento creato da un utente: niente
// proprietà fuori dallo schema, identificativo e documento di riferimento
// assegnati dall'archivio, un nome, una categoria nota, benefici con un nome.
// Restituisce il messaggio per l'utente, "" se il talento va bene.
func ValidaTalentoUtente() func(ctx context.Context, dati json.RawMessage) (string, error) {
	return func(_ context.Context, dati json.RawMessage) (string, error) {
		var chiavi map[string]json.RawMessage
		if err := json.Unmarshal(dati, &chiavi); err != nil {
			return "talento non leggibile", nil
		}
		for _, riservata := range []string{"id", "documentazione-di-riferimento"} {
			if _, ok := chiavi[riservata]; ok {
				return fmt.Sprintf("la proprietà %q è assegnata dall'archivio e non va indicata", riservata), nil
			}
		}
		var t Talento
		decoder := json.NewDecoder(bytes.NewReader(dati))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&t); err != nil {
			return "talento non valido: " + strings.TrimPrefix(err.Error(), "json: "), nil
		}
		if strings.TrimSpace(t.Nome) == "" {
			return "il nome è obbligatorio", nil
		}
		switch t.Categoria {
		case "Origine", "Generale", "Dono Epico":
		default:
			return fmt.Sprintf("categoria %q non valida: Origine, Generale o Dono Epico", t.Categoria), nil
		}
		for _, b := range t.Benefici {
			if strings.TrimSpace(b.Nome) == "" {
				return "c'è un beneficio senza nome", nil
			}
		}
		return "", nil
	}
}

// AssegnaIdentificativiTalento dà ai benefici e alle loro scelte gli id che il
// personaggio usa per rispondere (id-scelta), ricavati dai nomi con l'id del
// contenuto davanti (la forma di contenuti.TipoRegistrato.Normalizza).
func AssegnaIdentificativiTalento() func(ctx context.Context, id string, dati json.RawMessage) (json.RawMessage, error) {
	return func(_ context.Context, id string, dati json.RawMessage) (json.RawMessage, error) {
		var doc map[string]interface{}
		decoder := json.NewDecoder(bytes.NewReader(dati))
		decoder.UseNumber()
		if err := decoder.Decode(&doc); err != nil {
			return nil, fmt.Errorf("talenti.AssegnaIdentificativi: %w", err)
		}
		tratto.AssegnaIdentificativi(id, id, "Talento", doc["benefici"])
		var out bytes.Buffer
		encoder := json.NewEncoder(&out)
		encoder.SetEscapeHTML(false)
		if err := encoder.Encode(doc); err != nil {
			return nil, fmt.Errorf("talenti.AssegnaIdentificativi: %w", err)
		}
		return json.RawMessage(bytes.TrimSpace(out.Bytes())), nil
	}
}
