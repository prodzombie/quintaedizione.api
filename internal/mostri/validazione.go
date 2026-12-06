package mostri

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

// TipoContenuto è il tipo di contenuto dell'archivio per i mostri creati
// dagli utenti (schema DatiMostro).
const TipoContenuto = "mostro"

// ValidaMostroUtente controlla un mostro creato da un utente (schema
// DatiMostro dello swagger), per ciò che lo schema non può esprimere: lo
// schema è condiviso con il catalogo e lascia passare proprietà in più, che
// qui non sono ammesse; identificativo e documento di riferimento li assegna
// l'archivio; i punti esperienza hanno al più un valore base e uno "nella
// tana"; gli habitat indicati esistono (habitatEsiste: del catalogo o un
// contenuto di tipo habitat visibile a chi salva; nil non controlla).
// Restituisce il messaggio per l'utente, "" se il mostro va bene.
func ValidaMostroUtente(habitatEsiste func(ctx context.Context, id string) (bool, error)) func(ctx context.Context, dati json.RawMessage) (string, error) {
	return func(ctx context.Context, dati json.RawMessage) (string, error) {
		var chiavi map[string]json.RawMessage
		if err := json.Unmarshal(dati, &chiavi); err != nil {
			return "mostro non leggibile", nil
		}
		for _, riservata := range []string{"id", "documentazione-di-riferimento"} {
			if _, ok := chiavi[riservata]; ok {
				return fmt.Sprintf("la proprietà %q è assegnata dall'archivio e non va indicata", riservata), nil
			}
		}
		var m Mostro
		decoder := json.NewDecoder(bytes.NewReader(dati))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&m); err != nil {
			return "mostro non valido: " + strings.TrimPrefix(err.Error(), "json: "), nil
		}
		if strings.TrimSpace(m.Nome) == "" {
			return "il nome è obbligatorio", nil
		}
		if m.GradoSfida != nil && *m.GradoSfida < 0 {
			return "il grado sfida non può essere negativo", nil
		}
		base, tana := 0, 0
		for _, pe := range m.PuntiEsperienza {
			if pe.Valore < 0 {
				return "i punti esperienza non possono essere negativi", nil
			}
			if pe.Situazione == nil || *pe.Situazione == "" {
				base++
			} else {
				tana++
			}
		}
		if base > 1 || tana > 1 {
			return "punti-esperienza: al più un valore base e uno \"nella tana\"", nil
		}
		if msg := validaKaiju(m); msg != "" {
			return msg, nil
		}
		if msg := validaFasi(m); msg != "" {
			return msg, nil
		}
		visti := map[string]bool{}
		for _, h := range m.Habitat {
			id := strings.TrimSpace(h.IDHabitat)
			if id == "" {
				return "habitat: manca l'id dell'habitat", nil
			}
			if visti[id] {
				return fmt.Sprintf("habitat: %q compare due volte", id), nil
			}
			visti[id] = true
			if habitatEsiste != nil {
				ok, err := habitatEsiste(ctx, id)
				if err != nil {
					return "", err
				}
				if !ok {
					return fmt.Sprintf("habitat: %q non esiste (né nel catalogo né tra gli habitat che puoi vedere)", id), nil
				}
			}
		}
		return "", nil
	}
}
