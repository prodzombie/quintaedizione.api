package background

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"quintaedizione.api/internal/common"
)

// Background creati dagli utenti: il tipo di contenuto "background"
// dell'archivio (schema DatiBackground dello swagger), con i controlli che lo
// schema non può esprimere.

// TipoContenuto: contenuti con lo schema DatiBackground
const TipoContenuto = "background"

// tipi dei contenuti a cui un background può rimandare
const (
	tipoContenutoTalento = "talento"
	tipoContenutoOggetto = "oggetto"
	prefissoContenuto    = "cu-"
)

// Riferimenti dice se ciò a cui un background rimanda esiste.
type Riferimenti struct {
	// TalentoCatalogo: l'id è di un talento del catalogo
	TalentoCatalogo func(ctx context.Context, id string) (bool, error)
	// OggettoCatalogo: l'id è di un oggetto del catalogo (anche uno strumento)
	OggettoCatalogo func(ctx context.Context, id string) (bool, error)
	// ContenutoVisibile: l'id è di un contenuto di quel tipo che chi chiama
	// può vedere (suo, oppure pubblico)
	ContenutoVisibile func(ctx context.Context, id, tipo string) (bool, error)
}

// ValidaBackgroundUtente controlla un background creato da un utente: niente
// proprietà fuori dallo schema, identificativo e documento di riferimento
// assegnati dall'archivio, un nome; caratteristiche e abilità senza doppioni;
// talento, strumenti e oggetti dell'equipaggiamento che esistono, nel
// catalogo o tra i contenuti che chi salva può vedere. Restituisce il
// messaggio per l'utente, "" se il background va bene.
func ValidaBackgroundUtente(rif Riferimenti) func(ctx context.Context, dati json.RawMessage) (string, error) {
	return func(ctx context.Context, dati json.RawMessage) (string, error) {
		var chiavi map[string]json.RawMessage
		if err := json.Unmarshal(dati, &chiavi); err != nil {
			return "background non leggibile", nil
		}
		for _, riservata := range []string{"id", "documentazione-di-riferimento"} {
			if _, ok := chiavi[riservata]; ok {
				return fmt.Sprintf("la proprietà %q è assegnata dall'archivio e non va indicata", riservata), nil
			}
		}
		var b Background
		decoder := json.NewDecoder(bytes.NewReader(dati))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&b); err != nil {
			return "background non valido: " + strings.TrimPrefix(err.Error(), "json: "), nil
		}
		if strings.TrimSpace(b.Nome) == "" {
			return "il nome è obbligatorio", nil
		}
		viste := map[common.Caratteristica]bool{}
		for _, c := range b.CaratteristicheAssociate {
			if viste[c] {
				return fmt.Sprintf("caratteristiche-associate: %s compare più di una volta", c), nil
			}
			viste[c] = true
		}
		abilita := map[common.Abilita]bool{}
		for _, a := range b.CompetenzaAbilita {
			if abilita[a.AbilitaID] {
				return fmt.Sprintf("competenza-abilità: %s compare più di una volta", a.AbilitaID), nil
			}
			abilita[a.AbilitaID] = true
		}

		esiste := func(id, tipo string, catalogo func(ctx context.Context, id string) (bool, error)) (bool, error) {
			if strings.HasPrefix(id, prefissoContenuto) {
				return rif.ContenutoVisibile(ctx, id, tipo)
			}
			return catalogo(ctx, id)
		}
		if b.IDTalento != nil && strings.TrimSpace(*b.IDTalento) != "" {
			ok, err := esiste(*b.IDTalento, tipoContenutoTalento, rif.TalentoCatalogo)
			if err != nil {
				return "", err
			}
			if !ok {
				return fmt.Sprintf("talento %q non trovato", *b.IDTalento), nil
			}
		}
		for _, u := range b.CompetenzaUtensili {
			ok, err := esiste(u.IDUtensile, tipoContenutoOggetto, rif.OggettoCatalogo)
			if err != nil {
				return "", err
			}
			if !ok {
				return fmt.Sprintf("competenza-utensili: strumento %q non trovato", u.IDUtensile), nil
			}
		}
		if b.Equipaggiamento != nil {
			for _, id := range idOggettiEquipaggiamento(b.Equipaggiamento) {
				ok, err := esiste(id, tipoContenutoOggetto, rif.OggettoCatalogo)
				if err != nil {
					return "", err
				}
				if !ok {
					return fmt.Sprintf("equipaggiamento: oggetto %q non trovato", id), nil
				}
			}
		}
		return "", nil
	}
}

// idOggettiEquipaggiamento: gli id degli oggetti delle opzioni (via JSON, per
// non dipendere dalla forma Go delle opzioni)
func idOggettiEquipaggiamento(eq *common.EquipaggiamentoDiPartenza) []string {
	dati, err := json.Marshal(eq)
	if err != nil {
		return nil
	}
	var opzioni map[string]struct {
		Oggetti []struct {
			IDOggetto string `json:"id-oggetto"`
		} `json:"oggetti"`
	}
	if json.Unmarshal(dati, &opzioni) != nil {
		return nil
	}
	var ids []string
	for _, o := range opzioni {
		for _, x := range o.Oggetti {
			if x.IDOggetto != "" {
				ids = append(ids, x.IDOggetto)
			}
		}
	}
	return ids
}
