package specie

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"quintaedizione.api/internal/common"
	"quintaedizione.api/internal/common/tratto"
)

// Specie create dagli utenti: il tipo di contenuto "specie" dell'archivio
// (schema DatiSpecie dello swagger), con i controlli che lo schema non può
// esprimere e gli identificativi interni che nel catalogo genera la pipeline.

// TipoContenuto: contenuti con lo schema DatiSpecie
const TipoContenuto = "specie"

// sorgente: il valore di Tratto.tipo-di-sorgente per i tratti di una specie
const sorgente = "Specie"

// ValidaSpecieUtente controlla una specie creata da un utente: lo schema è
// condiviso con il catalogo nelle sue parti (Tratto, Lignaggio) e lascia
// passare proprietà in più, che qui non sono ammesse; identificativo e
// documento di riferimento li assegna l'archivio; taglia e velocità devono
// essere valori noti; tratti e lignaggi hanno un nome, e due lignaggi non
// hanno lo stesso nome (il loro id viene dal nome). Restituisce il messaggio
// per l'utente, "" se la specie va bene.
func ValidaSpecieUtente() func(ctx context.Context, dati json.RawMessage) (string, error) {
	return func(_ context.Context, dati json.RawMessage) (string, error) {
		var chiavi map[string]json.RawMessage
		if err := json.Unmarshal(dati, &chiavi); err != nil {
			return "specie non leggibile", nil
		}
		for _, riservata := range []string{"id", "documentazione-di-riferimento"} {
			if _, ok := chiavi[riservata]; ok {
				return fmt.Sprintf("la proprietà %q è assegnata dall'archivio e non va indicata", riservata), nil
			}
		}
		var s Specie
		decoder := json.NewDecoder(bytes.NewReader(dati))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&s); err != nil {
			return "specie non valida: " + strings.TrimPrefix(err.Error(), "json: "), nil
		}
		if strings.TrimSpace(s.Nome) == "" {
			return "il nome è obbligatorio", nil
		}
		if strings.TrimSpace(string(s.Tipo)) == "" {
			return "il tipo di creatura è obbligatorio (es. Umanoide)", nil
		}
		if !s.Taglia.Valid() {
			return fmt.Sprintf("taglia %q non valida", s.Taglia), nil
		}
		corsa := false
		for _, v := range s.Velocità {
			if v.Valore <= 0 {
				return fmt.Sprintf("velocità %s: il valore deve essere maggiore di zero", v.Tipo), nil
			}
			corsa = corsa || v.Tipo == common.VelocitaCorsa
		}
		if !corsa {
			return "manca la velocità di corsa (velocità con tipo Corsa)", nil
		}
		for _, t := range s.Tratti {
			if strings.TrimSpace(t.Nome) == "" {
				return "c'è un tratto senza nome", nil
			}
		}
		nomi := map[string]bool{}
		for _, l := range s.Lignaggio {
			nome := strings.ToLower(strings.TrimSpace(l.Nome))
			if nome == "" {
				return "c'è un lignaggio senza nome", nil
			}
			if nomi[nome] {
				return fmt.Sprintf("il lignaggio %q compare più di una volta", l.Nome), nil
			}
			nomi[nome] = true
			for _, t := range l.Tratti {
				if strings.TrimSpace(t.Nome) == "" {
					return fmt.Sprintf("nel lignaggio %q c'è un tratto senza nome", l.Nome), nil
				}
			}
		}
		return "", nil
	}
}

// AssegnaIdentificativiSpecie dà a tratti, lignaggi e scelte di una specie
// creata da un utente gli id che il personaggio usa per indicarli
// (id-lignaggio, id-scelta), ricavati dai nomi con l'id del contenuto davanti,
// così restano gli stessi quando la specie si aggiorna; scrive in ogni tratto
// la sua sorgente (la forma di contenuti.TipoRegistrato.Normalizza).
func AssegnaIdentificativiSpecie() func(ctx context.Context, id string, dati json.RawMessage) (json.RawMessage, error) {
	return func(_ context.Context, id string, dati json.RawMessage) (json.RawMessage, error) {
		var doc map[string]interface{}
		decoder := json.NewDecoder(bytes.NewReader(dati))
		decoder.UseNumber()
		if err := decoder.Decode(&doc); err != nil {
			return nil, fmt.Errorf("specie.AssegnaIdentificativi: %w", err)
		}
		tratto.AssegnaIdentificativi(id, id, sorgente, doc["tratti"])
		usati := map[string]bool{}
		for _, l := range tratto.Voci(doc["lignaggio"]) {
			nome, _ := l["nome"].(string)
			idL := tratto.Unico(usati, fmt.Sprintf("%s-lignaggio-%s", id, tratto.Slug(nome)))
			l["id"] = idL
			tratto.AssegnaIdentificativi(idL, id, sorgente, l["tratti"])
		}
		var out bytes.Buffer
		encoder := json.NewEncoder(&out)
		encoder.SetEscapeHTML(false)
		if err := encoder.Encode(doc); err != nil {
			return nil, fmt.Errorf("specie.AssegnaIdentificativi: %w", err)
		}
		return json.RawMessage(bytes.TrimSpace(out.Bytes())), nil
	}
}

