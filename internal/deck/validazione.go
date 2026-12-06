package deck

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"quintaedizione.api/internal/contenuti"
	"quintaedizione.api/internal/incantesimi"
)

// Controlli che gli schemi dello swagger non possono esprimere, per i due
// tipi di contenuto dei mazzi. Restituiscono il messaggio per l'utente, o ""
// se i dati vanno bene (la forma di contenuti.TipoRegistrato.Semantica).

// TrovaContenuto legge un contenuto per id senza regole di visibilità (nil se
// non esiste): serve solo a sapere se un riferimento punta a qualcosa.
type TrovaContenuto func(ctx context.Context, id string) (*contenuti.Contenuto, error)

// ValidaIncantesimoUtente controlla un incantesimo creato da un utente
// (schema DatiIncantesimo). Lo schema è condiviso con il catalogo e lascia
// passare proprietà in più: qui non sono ammesse, e identificativo e
// documento di riferimento li assegna l'archivio.
//
// classeVisibile dice se un id è di una classe creata da un utente che chi
// salva può vedere: `classi` può indicarla accanto alle classi del catalogo.
func ValidaIncantesimoUtente(repo Repository, classeVisibile func(ctx context.Context, id string) (bool, error)) func(ctx context.Context, dati json.RawMessage) (string, error) {
	return func(ctx context.Context, dati json.RawMessage) (string, error) {
		var chiavi map[string]json.RawMessage
		if err := json.Unmarshal(dati, &chiavi); err != nil {
			return "incantesimo non leggibile", nil
		}
		for _, riservata := range []string{"id", "documentazione-di-riferimento"} {
			if _, ok := chiavi[riservata]; ok {
				return fmt.Sprintf("la proprietà %q è assegnata dall'archivio e non va indicata", riservata), nil
			}
		}
		var inc incantesimi.Incantesimo
		decoder := json.NewDecoder(bytes.NewReader(dati))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&inc); err != nil {
			return "incantesimo non valido: " + strings.TrimPrefix(err.Error(), "json: "), nil
		}
		if inc.TipoElemento != "incantesimo" {
			return `tipo-elemento deve essere "incantesimo"`, nil
		}
		if strings.TrimSpace(inc.Descrizione) == "" {
			return "la descrizione è obbligatoria", nil
		}
		nomi, err := repo.NomiClassi(ctx)
		if err != nil {
			return "", err
		}
		for _, id := range inc.Classi {
			if _, ok := nomi[id]; ok {
				continue
			}
			if èContenuto(id) && classeVisibile != nil {
				visibile, err := classeVisibile(ctx, id)
				if err != nil {
					return "", err
				}
				if visibile {
					continue
				}
			}
			return fmt.Sprintf("classe %q non trovata (classi va valorizzato con gli id delle classi)", id), nil
		}
		return "", nil
	}
}

// ValidaDeck controlla un mazzo salvato (schema Deck): le classi devono
// esistere, le sottoclassi appartenere alla propria classe, gli incantesimi
// esistere nel catalogo o nell'archivio.
func ValidaDeck(svc Service, repo Repository, trova TrovaContenuto) func(ctx context.Context, dati json.RawMessage) (string, error) {
	riconosci := svc.(*service).riconosci
	return func(ctx context.Context, dati json.RawMessage) (string, error) {
		var d DeckSalvato
		if err := json.Unmarshal(dati, &d); err != nil {
			return "mazzo non leggibile", nil
		}
		if _, err := riconosci(ctx, d.Classi); err != nil {
			if richiesta, ok := err.(*ErrRichiesta); ok {
				return richiesta.Messaggio, nil
			}
			return "", err
		}
		var dalCatalogo []string
		for _, id := range d.Incantesimi {
			if !èContenuto(id) {
				dalCatalogo = append(dalCatalogo, id)
				continue
			}
			c, err := trova(ctx, id)
			if err != nil {
				return "", err
			}
			if c == nil || c.Tipo != TipoIncantesimo {
				return fmt.Sprintf("incantesimo %q non trovato", id), nil
			}
		}
		if len(dalCatalogo) > 0 {
			voci, err := repo.IncantesimiPerID(ctx, dalCatalogo)
			if err != nil {
				return "", err
			}
			esiste := map[string]bool{}
			for _, v := range voci {
				esiste[v.ID] = true
			}
			for _, id := range dalCatalogo {
				if !esiste[id] {
					return fmt.Sprintf("incantesimo %q non trovato", id), nil
				}
			}
		}
		return "", nil
	}
}
