package normalizer

import (
	"context"
	"fmt"
)

// CrossValidator esegue validazioni incrociate sui dati normalizzati
// Autocorregge i valori inconsistenti dove possibile
type CrossValidator struct{}

func NewCrossValidator() *CrossValidator {
	return &CrossValidator{}
}

// Valida è il dispatcher generico per tipo
// Restituisce una lista di warning/errori autocorretti
func (v *CrossValidator) Valida(
	ctx context.Context,
	tipo string,
	dati map[string]interface{},
) []string {
	switch tipo {
	case "mostri":
		return v.ValidaMostro(ctx, dati)
	case "incantesimi":
		return v.ValidaIncantesimo(ctx, dati)
	case "specie":
		return v.ValidaSpecie(ctx, dati)
	case "classi":
		return v.ValidaClasse(ctx, dati)
	case "background":
		return v.ValidaBackground(ctx, dati)
	case "talenti":
		return v.ValidaTalento(ctx, dati)
	case "condizioni":
		return v.ValidaCondizione(ctx, dati)
	case "maestrie":
		return v.ValidaMaestria(ctx, dati)
	case "oggetti":
		return v.ValidaOggetto(ctx, dati)
	case "regole":
		return v.ValidaRegola(ctx, dati)
	default:
		return nil
	}
}

// ---------------------------------------------------------------------------
// MOSTRI
// ---------------------------------------------------------------------------

func (v *CrossValidator) ValidaMostro(
	ctx context.Context,
	dati map[string]interface{},
) []string {
	errori := []string{}

	// GS e bonus competenza devono essere coerenti
	gs, hasGS := toInt(dati["grado-sfida"])
	bp, hasBP := toInt(dati["bonus-competenza"])

	if hasGS && hasBP {
		expectedBP := gsToBonusCompetenza(gs)
		if bp != expectedBP {
			errori = append(errori, fmt.Sprintf(
				"bonus-competenza %d non coerente con GS %d (atteso %d) — autocorretto",
				bp, gs, expectedBP))
			dati["bonus-competenza"] = expectedBP // ✅ autocorreggi
		}
	} else if hasGS && !hasBP {
		// Calcola il bonus competenza dal GS se mancante
		dati["bonus-competenza"] = gsToBonusCompetenza(gs)
	}

	// Modificatori caratteristiche devono essere coerenti con i valori
	if cars, ok := dati["caratteristiche"].([]interface{}); ok {
		for _, c := range cars {
			if cm, ok := c.(map[string]interface{}); ok {
				valore, okV := toInt(cm["valore"])
				mod, okM := toInt(cm["modificatore"])
				if okV {
					expectedMod := (valore - 10) / 2
					if okM && mod != expectedMod {
						errori = append(errori, fmt.Sprintf(
							"modificatore %d non coerente con valore %d (atteso %d) — autocorretto",
							mod, valore, expectedMod))
					}
					cm["modificatore"] = expectedMod // ✅ autocorreggi sempre
				}
			}
		}
	}

	// Classe armatura minimo 0
	if ca, ok := toInt(dati["classe-armatura"]); ok {
		if ca < 0 {
			errori = append(errori, "classe-armatura negativa — impostata a 10")
			dati["classe-armatura"] = 10
		}
	}

	return errori
}

// ---------------------------------------------------------------------------
// INCANTESIMI
// ---------------------------------------------------------------------------

func (v *CrossValidator) ValidaIncantesimo(
	ctx context.Context,
	dati map[string]interface{},
) []string {
	errori := []string{}

	// Livello 0 → trucchetto → sempre-preparato = true
	if livello, ok := toInt(dati["livello"]); ok && livello == 0 {
		if sp, ok := dati["sempre-preparato"].(bool); !ok || !sp {
			dati["sempre-preparato"] = true
			errori = append(errori, "trucchetto (livello 0): sempre-preparato impostato a true")
		}
	}

	// Componente M → deve avere componenti-materiali
	if comps, ok := dati["componenti"].([]interface{}); ok {
		hasM := false
		for _, c := range comps {
			if fmt.Sprintf("%v", c) == "M" {
				hasM = true
				break
			}
		}
		if hasM {
			if mat, ok := dati["componenti-materiali"].(string); !ok || mat == "" {
				errori = append(errori,
					"componente M presente ma componenti-materiali mancanti")
				// Non bloccante — l'incantesimo viene inserito comunque
			}
		}
	}

	// Concentrazione → durata deve contenere "Concentrazione"
	if conc, ok := dati["concentrazione"].(bool); ok && conc {
		if dur, ok := dati["durata"].(string); ok {
			if dur != "" && dur != "Concentrazione" {
				// Normalizza la durata per includere "Concentrazione"
				if len(dur) > 0 && dur[:13] != "Concentrazion" {
					dati["durata"] = "Concentrazione, " + dur
				}
			}
		}
	}

	return errori
}

// ---------------------------------------------------------------------------
// SPECIE
// ---------------------------------------------------------------------------

func (v *CrossValidator) ValidaSpecie(
	ctx context.Context,
	dati map[string]interface{},
) []string {
	errori := []string{}

	// Velocità corsa deve essere > 0
	if velocita, ok := dati["velocità"].([]interface{}); ok {
		for _, vel := range velocita {
			if vm, ok := vel.(map[string]interface{}); ok {
				if val, ok := toInt(vm["valore"]); ok && val < 0 {
					errori = append(errori,
						fmt.Sprintf("velocità negativa (%d) — impostata a 0", val))
					vm["valore"] = 0
				}
			}
		}
	}

	return errori
}

// ---------------------------------------------------------------------------
// CLASSI
// ---------------------------------------------------------------------------

func (v *CrossValidator) ValidaClasse(
	ctx context.Context,
	dati map[string]interface{},
) []string {
	errori := []string{}

	// Bonus competenza deve crescere con il livello
	if props, ok := dati["proprietà-di-classe"].([]interface{}); ok {
		prevBP := 0
		for _, prop := range props {
			if pm, ok := prop.(map[string]interface{}); ok {
				if bp, ok := toInt(pm["bonus-competenza"]); ok {
					if bp < prevBP {
						errori = append(errori, fmt.Sprintf(
							"bonus-competenza %d diminuisce rispetto al livello precedente (%d)",
							bp, prevBP))
					}
					prevBP = bp
				}
			}
		}
	}

	return errori
}

// ---------------------------------------------------------------------------
// BACKGROUND
// ---------------------------------------------------------------------------

func (v *CrossValidator) ValidaBackground(
	ctx context.Context,
	dati map[string]interface{},
) []string {
	// Le competenze abilità devono essere esattamente 2 per il background standard
	errori := []string{}

	if abil, ok := dati["competenza-abilità"].([]interface{}); ok {
		if len(abil) != 2 {
			errori = append(errori, fmt.Sprintf(
				"competenza-abilità: attese 2, trovate %d", len(abil)))
		}
	}

	return errori
}

// ---------------------------------------------------------------------------
// TALENTI
// ---------------------------------------------------------------------------

func (v *CrossValidator) ValidaTalento(
	ctx context.Context,
	dati map[string]interface{},
) []string {
	// I talenti di origine non dovrebbero avere prerequisiti
	errori := []string{}

	if cat, ok := dati["categoria"].(string); ok && cat == "Origine" {
		if prereq, ok := dati["prerequisiti"].([]interface{}); ok {
			if len(prereq) > 0 {
				errori = append(errori,
					"talento di Origine con prerequisiti — verifica correttezza")
			}
		}
	}

	return errori
}

// ---------------------------------------------------------------------------
// CONDIZIONI
// ---------------------------------------------------------------------------

func (v *CrossValidator) ValidaCondizione(
	ctx context.Context,
	dati map[string]interface{},
) []string {
	errori := []string{}

	// Il campo nome deve essere un oggetto con categoria e tipo-di-condizione
	nomeMap, ok := dati["nome"].(map[string]interface{})
	if !ok {
		errori = append(errori,
			"campo 'nome' deve essere un oggetto {categoria, tipo-di-condizione}")
		return errori
	}

	if _, ok := nomeMap["tipo-di-condizione"].(string); !ok {
		errori = append(errori, "campo 'nome.tipo-di-condizione' mancante")
	}

	if cat, ok := nomeMap["categoria"].(string); !ok || cat != "Condizione" {
		nomeMap["categoria"] = "Condizione" // autocorreggi
	}

	return errori
}

// ---------------------------------------------------------------------------
// MAESTRIE
// ---------------------------------------------------------------------------

func (v *CrossValidator) ValidaMaestria(
	ctx context.Context,
	dati map[string]interface{},
) []string {
	// Le maestrie devono avere almeno un'arma associata
	errori := []string{}

	if armi, ok := dati["armi"].([]interface{}); ok {
		if len(armi) == 0 {
			errori = append(errori,
				"maestria senza armi associate — verifica correttezza")
		}
	}

	return errori
}

// ---------------------------------------------------------------------------
// OGGETTI
// ---------------------------------------------------------------------------

func (v *CrossValidator) ValidaOggetto(
	ctx context.Context,
	dati map[string]interface{},
) []string {
	errori := []string{}

	// Quantità deve essere >= 1
	if q, ok := toInt(dati["quantita"]); ok && q < 1 {
		errori = append(errori, "quantita < 1 — impostata a 1")
		dati["quantita"] = 1
	}

	return errori
}

// ---------------------------------------------------------------------------
// REGOLE
// ---------------------------------------------------------------------------

func (v *CrossValidator) ValidaRegola(
	ctx context.Context,
	dati map[string]interface{},
) []string {
	// Le regole non hanno validazioni incrociate particolari
	return nil
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func gsToBonusCompetenza(gs int) int {
	switch {
	case gs <= 4:
		return 2
	case gs <= 8:
		return 3
	case gs <= 12:
		return 4
	case gs <= 16:
		return 5
	case gs <= 20:
		return 6
	case gs <= 24:
		return 7
	case gs <= 28:
		return 8
	default:
		return 9
	}
}