package oggetti

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// chiaveProprieta è la chiave di Oggetto.proprieta che corrisponde a ogni
// tipo di oggetto.
var chiaveProprieta = map[TipoOggetto]string{
	TipoOggettoArma:                     "arma",
	TipoOggettoArmatura:                 "armatura",
	TipoOggettoUtensile:                 "utensile",
	TipoOggettoAttrezzaturaAvventuriero: "attrezzatura-avventuriero",
	TipoOggettoFocusIncantesimo:         "focus-incantesimo",
	TipoOggettoCiboBevandeAlloggio:      "cibo-bevande-alloggio",
	TipoOggettoCavalcaturaVeicolo:       "cavalcatura-veicolo",
}

// ChiaviProprieta restituisce, per ogni tipo di oggetto, la chiave di
// Oggetto.proprieta che gli corrisponde.
func ChiaviProprieta() map[string]string {
	out := make(map[string]string, len(chiaveProprieta))
	for tipo, chiave := range chiaveProprieta {
		out[string(tipo)] = chiave
	}
	return out
}

// ValidaOggettoUtente controlla un oggetto creato da un utente (schema
// DatiOggetto dello swagger), per ciò che lo schema non può esprimere: lo
// schema è condiviso con il catalogo e lascia passare proprietà in più, che
// qui non sono ammesse; identificativo e documento di riferimento li assegna
// l'archivio; in proprieta può esserci solo la chiave del tipo dell'oggetto.
// Restituisce il messaggio per l'utente, "" se l'oggetto va bene.
func ValidaOggettoUtente() func(ctx context.Context, dati json.RawMessage) (string, error) {
	return func(_ context.Context, dati json.RawMessage) (string, error) {
		var chiavi map[string]json.RawMessage
		if err := json.Unmarshal(dati, &chiavi); err != nil {
			return "oggetto non leggibile", nil
		}
		for _, riservata := range []string{"id", "documentazione-di-riferimento"} {
			if _, ok := chiavi[riservata]; ok {
				return fmt.Sprintf("la proprietà %q è assegnata dall'archivio e non va indicata", riservata), nil
			}
		}
		var o Oggetto
		decoder := json.NewDecoder(bytes.NewReader(dati))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&o); err != nil {
			return "oggetto non valido: " + strings.TrimPrefix(err.Error(), "json: "), nil
		}
		if strings.TrimSpace(o.Nome) == "" {
			return "il nome è obbligatorio", nil
		}
		attesa, ok := chiaveProprieta[o.TipoOggetto]
		if !ok {
			return fmt.Sprintf("tipo-oggetto %q non valido", o.TipoOggetto), nil
		}
		if o.Quantita < 1 {
			return "la quantità deve essere almeno 1", nil
		}
		var proprieta map[string]json.RawMessage
		if grezze, ok := chiavi["proprieta"]; ok {
			if err := json.Unmarshal(grezze, &proprieta); err != nil {
				return "proprieta non leggibile", nil
			}
		}
		var estranee []string
		for chiave := range proprieta {
			if chiave != attesa {
				estranee = append(estranee, chiave)
			}
		}
		if len(estranee) > 0 {
			sort.Strings(estranee)
			return fmt.Sprintf("un oggetto di tipo %q può avere in proprieta la sola chiave %q, non %s",
				o.TipoOggetto, attesa, strings.Join(estranee, ", ")), nil
		}
		return "", nil
	}
}
