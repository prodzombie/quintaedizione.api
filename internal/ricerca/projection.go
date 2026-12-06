package ricerca

// ApplicaProjection filtra i campi di un risultato
// I campi-in-risposta usano i nomi JSON (con trattini)
// che corrispondono esattamente alle chiavi della mappa
// ottenuta dal JSON round-trip del modello Go
func ApplicaProjection(record map[string]interface{}, campiInRisposta []string) map[string]interface{} {
    if len(campiInRisposta) == 0 {
        return record
    }

    for _, c := range campiInRisposta {
        if c == "*" {
            return record
        }
    }

    result := make(map[string]interface{})
    campiSet := make(map[string]bool, len(campiInRisposta))
    for _, c := range campiInRisposta {
        campiSet[c] = true
    }

    for k, v := range record {
        if campiSet[k] {
            result[k] = v
        }
    }

    return result
}

// ValidaTipi verifica che tutti i tipi richiesti siano validi
func ValidaTipi(tipi []string) ([]TipoRicerca, error) {
	var result []TipoRicerca
	for _, t := range tipi {
		tipo := TipoRicerca(t)
		if !TipiValidi[tipo] {
			return nil, ErrTipoNonValido
		}
		result = append(result, tipo)
	}
	return result, nil
}

// ValidaContesto valida l'intero ContestoRicerca
func ValidaContesto(req ContestoRicerca) error {
	if len(req.Tipi) == 0 {
		return ErrTipiMancanti
	}

	for _, t := range req.Tipi {
		if !TipiValidi[TipoRicerca(t)] {
			return ErrTipoNonValido
		}
	}

	if req.Condizione != nil {
		if *req.Condizione != "and" && *req.Condizione != "or" {
			return ErrCondizioneNonValida
		}
	}

	if req.Sort != nil {
		if *req.Sort != "asc" && *req.Sort != "desc" {
			return ErrSortNonValido
		}
	}

	return nil
}