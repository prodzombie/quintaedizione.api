package personaggi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
)

// Lettore legge una voce di un dominio per id (un service del catalogo).
type Lettore func(ctx context.Context, id string) (interface{}, error)

// CatalogoDaServizi è il Catalogo fatto con i service dei domini: genere →
// lettore. Ogni voce passa per il suo JSON, così il calcolo vede le stesse
// chiavi di chi legge l'API.
type CatalogoDaServizi map[string]Lettore

// nonTrovato riconosce l'errore "non esiste" dei domini, che non hanno un
// tipo comune.
func nonTrovato(err error) bool {
	t := strings.ToLower(err.Error())
	return strings.Contains(t, "non trovat") || strings.Contains(t, "not found") || strings.Contains(t, "nessun oggetto trovato")
}

func (c CatalogoDaServizi) Leggi(ctx context.Context, genere, id string) (map[string]interface{}, error) {
	lettore, ok := c[genere]
	if !ok {
		return nil, fmt.Errorf("personaggi: nessun lettore per %q", genere)
	}
	voce, err := lettore(ctx, id)
	if err != nil {
		if nonTrovato(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("personaggi: lettura di %s %q: %w", genere, id, err)
	}
	if voce == nil || (reflect.ValueOf(voce).Kind() == reflect.Ptr && reflect.ValueOf(voce).IsNil()) {
		return nil, nil
	}
	dati, err := json.Marshal(voce)
	if err != nil {
		return nil, fmt.Errorf("personaggi: %s %q: %w", genere, id, err)
	}
	var doc map[string]interface{}
	if err := json.Unmarshal(dati, &doc); err != nil {
		return nil, fmt.Errorf("personaggi: %s %q: %w", genere, id, err)
	}
	return doc, nil
}

// ValidaPersonaggio controlla un personaggio salvato nell'archivio (schema
// Personaggio dello swagger) per ciò che lo schema non può esprimere: lo
// calcola, e un personaggio che non si riesce a calcolare non si salva.
// Restituisce il messaggio per l'utente, "" se il personaggio va bene.
func ValidaPersonaggio(svc Service) func(ctx context.Context, dati json.RawMessage) (string, error) {
	return func(ctx context.Context, dati json.RawMessage) (string, error) {
		var p Personaggio
		decoder := json.NewDecoder(bytes.NewReader(dati))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&p); err != nil {
			return "personaggio non valido: " + strings.TrimPrefix(err.Error(), "json: "), nil
		}
		if _, err := svc.Calcola(ctx, p); err != nil {
			if richiesta, ok := err.(*ErrRichiesta); ok {
				return richiesta.Messaggio, nil
			}
			return "", err
		}
		return "", nil
	}
}
