package normalizer

import (
	"fmt"
	"strings"
)

// ============================================================================
// NORMALIZER
// Valida e normalizza il JSON prodotto dal LLM prima che venga scritto nel DB.
// Ogni tipo ha il suo normalizzatore specifico che:
// 1. Verifica i campi obbligatori
// 2. Normalizza i valori degli enum (case-insensitive → valore corretto)
// 3. Genera l'ID se assente
// 4. Converte le unità di misura (piedi → metri)
// 5. Aggiunge i valori di default
// ============================================================================

// Result contiene il dato normalizzato o gli errori riscontrati
type Result struct {
	Data     map[string]interface{}
	Errors   []string // bloccanti — l'entità viene scartata
	Warnings []string // non bloccanti — l'entità viene inserita con avviso
}

func (r *Result) addWarning(msg string) {
	r.Warnings = append(r.Warnings, msg)
}

func (r *Result) HasErrors() bool {
	return len(r.Errors) > 0
}

func (r *Result) addError(msg string) {
	r.Errors = append(r.Errors, msg)
}

// Normalize normalizza un'entità in base al suo tipo
func Normalize(tipo string, dati map[string]interface{}) (*Result, error) {
	result := &Result{Data: copyMap(dati)}

	// Aggiungi sempre il doc_riferimento di default
	if _, ok := result.Data["documentazione-di-riferimento"]; !ok {
		result.Data["documentazione-di-riferimento"] = "DND 2024"
	}

	switch tipo {
	case "incantesimi":
		normalizeIncantesimo(result)
	case "mostri":
		normalizeMostro(result)
	case "specie":
		normalizeSpecie(result)
	case "classi":
		normalizeClasse(result)
	case "background":
		normalizeBackground(result)
	case "talenti":
		normalizeTalento(result)
	case "condizioni":
		normalizeCondizione(result)
	case "maestrie":
		normalizeMaestria(result)
	case "oggetti":
		normalizeOggetto(result)
	case "regole":
		normalizeRegola(result)
	default:
		return nil, fmt.Errorf("tipo non supportato: %s", tipo)
	}

	// Genera ID se mancante
	if idVal, ok := result.Data["id"]; !ok || idVal == "" {
		if nome, ok := result.Data["nome"].(string); ok && nome != "" {
			result.Data["id"] = generateID(nome)
		} else {
			result.addError("campo 'id' o 'nome' obbligatorio per generare l'id")
		}
	}

	return result, nil
}

// ============================================================================
// INCANTESIMI
// ============================================================================

var scuoleMagia = map[string]string{
	"abiurazione": "Abiurazione", "divinazione": "Divinazione",
	"evocazione": "Evocazione", "invocazione": "Invocazione",
	"necromanzia": "Necromamzia", "necromamzia": "Necromamzia",
	"illusionismo": "Illusionismo", "illusione": "Illusionismo",
	"transmutazione": "Transmutazione", "incantamento": "Incantamento",
}

var componentiValide = map[string]bool{"V": true, "S": true, "M": true}

func normalizeIncantesimo(r *Result) {
	requireString(r, "nome")
	requireInt(r, "livello")
	requireString(r, "tempo-di-lancio")
	requireString(r, "durata")
	requireString(r, "descrizione")

	// Scuola di magia
	if scuola, ok := r.Data["scuola-di-magia"].(string); ok {
		if norm, found := scuoleMagia[strings.ToLower(scuola)]; found {
			r.Data["scuola-di-magia"] = norm
		} else {
			// ⚠️ Warning invece di errore — l'incantesimo viene inserito
			// con la scuola originale non normalizzata
			r.addWarning(fmt.Sprintf(
				"scuola-di-magia non riconosciuta: '%s' — inserita così com'è", scuola))
		}
	} else {
		// ❌ Errore bloccante — un incantesimo senza scuola è dati corrotti
		r.addError("campo 'scuola-di-magia' obbligatorio")
	}

	// Livello
	if livello, ok := toInt(r.Data["livello"]); ok {
		if livello < 0 || livello > 9 {
			r.addError(fmt.Sprintf("livello fuori range: %d (atteso 0-9)", livello))
		}
		r.Data["livello"] = livello
	}

	// Booleani con default false
	setBoolDefault(r.Data, "concentrazione", false)
	setBoolDefault(r.Data, "rituale", false)
	setBoolDefault(r.Data, "sempre-preparato", false)

	// Componenti
	if comps, ok := r.Data["componenti"].([]interface{}); ok {
		normalized := []string{}
		for _, c := range comps {
			cs := strings.ToUpper(fmt.Sprintf("%v", c))
			if componentiValide[cs] {
				normalized = append(normalized, cs)
			}
		}
		r.Data["componenti"] = normalized
	} else {
		r.Data["componenti"] = []string{}
	}

	// Gittata — converti piedi in metri se necessario
	normalizeGittata(r.Data)

	// Effetto incantesimo default
	if _, ok := r.Data["effetto-incantesimo"]; !ok {
		r.Data["effetto-incantesimo"] = []interface{}{}
	}

	// Classi — assicura sia un array
	if _, ok := r.Data["classi"].([]interface{}); !ok {
		r.Data["classi"] = []interface{}{}
	}
}

// ============================================================================
// MOSTRI
// ============================================================================

var tipiCreatura = map[string]string{
	"aberrazione": "Aberrazione", "bestia": "Bestia",
	"celestiale": "Celestiale", "costrutto": "Costrutto",
	"drago": "Drago", "elementale": "Elementale",
	"folletto": "Folletto", "gigante": "Gigante",
	"umanoide": "Umanoide", "mostruosità": "Mostruosità",
	"mostruosita": "Mostruosità", "demone": "Demone",
	"pianta": "Pianta", "non morto": "Non Morto",
	"melma": "Melma",
}

var taglie = map[string]string{
	"minuscola": "Minuscola", "piccola": "Piccola", "media": "Media",
	"grande": "Grande", "enorme": "Enorme", "gargantuesca": "Gargantuesca",
}

var caratteristiche = []string{
	"Forza", "Destrezza", "Costituzione",
	"Intelligenza", "Saggezza", "Carisma",
}

func normalizeMostro(r *Result) {
	requireString(r, "nome")

	// Tipo creatura
	if tc, ok := r.Data["tipo-creatura"].(string); ok {
		if norm, found := tipiCreatura[strings.ToLower(tc)]; found {
			r.Data["tipo-creatura"] = norm
		} else {
			r.addError(fmt.Sprintf("tipo-creatura non valido: %s", tc))
		}
	} else {
		r.addError("campo 'tipo-creatura' obbligatorio")
	}

	// Taglia
	if taglia, ok := r.Data["taglia"].(string); ok {
		if norm, found := taglie[strings.ToLower(taglia)]; found {
			r.Data["taglia"] = norm
		} else {
			r.addError(fmt.Sprintf("taglia non valida: %s", taglia))
		}
	} else {
		r.addError("campo 'taglia' obbligatorio")
	}

	// Numeri interi con default
	setIntDefault(r.Data, "classe-armatura", 10)
	setIntDefault(r.Data, "modificatore-iniziativa", 0)
	setIntDefault(r.Data, "grado-sfida", 0)
	setIntDefault(r.Data, "bonus-competenza", 2)

	// Velocità — converti piedi in metri
	if velocita, ok := r.Data["velocità"].([]interface{}); ok {
		for i, v := range velocita {
			if vm, ok := v.(map[string]interface{}); ok {
				normalizeVelocita(vm)
				velocita[i] = vm
			}
		}
		r.Data["velocità"] = velocita
	} else {
		r.Data["velocità"] = []interface{}{}
	}

	// Caratteristiche — verifica struttura
	if cars, ok := r.Data["caratteristiche"].([]interface{}); ok {
		for i, c := range cars {
			if cm, ok := c.(map[string]interface{}); ok {
				normalizeCaratteristica(cm)
				cars[i] = cm
			}
		}
	} else {
		// Genera caratteristiche di default a 10
		defaultCars := []interface{}{}
		for _, car := range caratteristiche {
			defaultCars = append(defaultCars, map[string]interface{}{
				"caratteristica": car,
				"valore":         10,
				"modificatore":   0,
			})
		}
		r.Data["caratteristiche"] = defaultCars
	}

	// Array vuoti di default
	for _, field := range []string{
		"abilità", "resistenze", "immunità", "vulnerabilità",
		"sensi", "linguaggi", "punti-esperienza",
		"tratti", "attacchi", "azioni", "risorse",
	} {
		if _, ok := r.Data[field].([]interface{}); !ok {
			r.Data[field] = []interface{}{}
		}
	}
}

func normalizeCaratteristica(cm map[string]interface{}) {
	if valore, ok := toInt(cm["valore"]); ok {
		cm["valore"] = valore
		// Ricalcola il modificatore se non presente o se il valore è cambiato
		cm["modificatore"] = (valore - 10) / 2
	} else {
		cm["valore"] = 10
		cm["modificatore"] = 0
	}
}

func normalizeVelocita(vm map[string]interface{}) {
	tipiVelocita := map[string]string{
		"corsa": "Corsa", "volo": "Volo", "nuoto": "Nuoto",
		"scavo": "Scavo", "arrampicata": "Arrampicata",
	}
	if tipo, ok := vm["tipo"].(string); ok {
		if norm, found := tipiVelocita[strings.ToLower(tipo)]; found {
			vm["tipo"] = norm
		}
	}
	// Converti piedi in metri
	if val, ok := toFloat(vm["valore"]); ok {
		if unita, ok := vm["unità-di-misura"].(string); ok {
			if strings.ToLower(unita) == "ft" || strings.ToLower(unita) == "piedi" {
				vm["valore"] = feetToMeters(val)
				vm["unità-di-misura"] = "m"
			} else {
				vm["valore"] = int(val)
			}
		} else {
			// Assume piedi se non specificato e valore > 10
			if val > 10 {
				vm["valore"] = feetToMeters(val)
			} else {
				vm["valore"] = int(val)
			}
			vm["unità-di-misura"] = "m"
		}
	}
}

// ============================================================================
// SPECIE
// ============================================================================

func normalizeSpecie(r *Result) {
	requireString(r, "nome")

	// Taglia
	if taglia, ok := r.Data["taglia"].(string); ok {
		if norm, found := taglie[strings.ToLower(taglia)]; found {
			r.Data["taglia"] = norm
		}
	} else {
		r.Data["taglia"] = "Media"
	}

	// Tipo default
	if _, ok := r.Data["tipo"].(string); !ok {
		r.Data["tipo"] = "Umanoide"
	}

	// Velocità
	if velocita, ok := r.Data["velocità"].([]interface{}); ok {
		for i, v := range velocita {
			if vm, ok := v.(map[string]interface{}); ok {
				normalizeVelocita(vm)
				velocita[i] = vm
			}
		}
	} else {
		r.Data["velocità"] = []interface{}{
			map[string]interface{}{
				"tipo":            "Corsa",
				"valore":          9,
				"unità-di-misura": "m",
			},
		}
	}

	// Lingua default
	if _, ok := r.Data["lingua"].([]interface{}); !ok {
		r.Data["lingua"] = []interface{}{}
	}

	// Tratti e lignaggio default
	for _, field := range []string{"tratti", "lignaggio"} {
		if _, ok := r.Data[field].([]interface{}); !ok {
			r.Data[field] = []interface{}{}
		}
	}
}

// ============================================================================
// CLASSI
// ============================================================================

var dadiVita = map[string]bool{
	"d6": true, "d8": true, "d10": true, "d12": true,
}

func normalizeClasse(r *Result) {
	requireString(r, "nome")

	// Dado vita
	if dado, ok := r.Data["dado-vita"].(string); ok {
		dado = strings.ToLower(dado)
		if !dadiVita[dado] {
			r.addError(fmt.Sprintf("dado-vita non valido: %s (valori: d6, d8, d10, d12)", dado))
		} else {
			r.Data["dado-vita"] = dado
		}
	} else {
		r.addError("campo 'dado-vita' obbligatorio")
	}

	// Array vuoti di default
	for _, field := range []string{
		"elenco-sottoclassi", "proprietà-di-classe",
	} {
		if _, ok := r.Data[field].([]interface{}); !ok {
			r.Data[field] = []interface{}{}
		}
	}
}

// ============================================================================
// BACKGROUND
// ============================================================================

var caratteristicheValide = map[string]bool{
	"Forza": true, "Destrezza": true, "Costituzione": true,
	"Intelligenza": true, "Saggezza": true, "Carisma": true,
}

var abilitaValide = map[string]string{
	"acrobazia": "Acrobazia", "atletica": "Atletica",
	"arcano": "Arcano", "addestrare animali": "Addestrare Animali",
	"furtività": "Furtività", "furtivita": "Furtività",
	"rapidità di mano": "Rapidità di mano",
	"religione":        "Religione", "sopravvivenza": "Sopravvivenza",
	"persuasione": "Persuasione", "inganno": "Inganno",
	"intimidire": "Intimidire", "indagare": "Indagare",
	"storia": "Storia", "medicina": "Medicina",
	"natura": "Natura", "percezione": "Percezione",
	"intrattenere": "Intrattenere", "intuizione": "Intuizione",
}

func normalizeBackground(r *Result) {
	requireString(r, "nome")

	// Caratteristiche associate — normalizza enum
	if cars, ok := r.Data["caratteristiche-associate"].([]interface{}); ok {
		normalized := []interface{}{}
		for _, c := range cars {
			cs := fmt.Sprintf("%v", c)
			if caratteristicheValide[cs] {
				normalized = append(normalized, cs)
			} else {
				// Prova normalizzazione case-insensitive
				for k, v := range map[string]string{
					"forza": "Forza", "destrezza": "Destrezza",
					"costituzione": "Costituzione", "intelligenza": "Intelligenza",
					"saggezza": "Saggezza", "carisma": "Carisma",
				} {
					if strings.ToLower(cs) == k {
						normalized = append(normalized, v)
						break
					}
				}
			}
		}
		r.Data["caratteristiche-associate"] = normalized
	} else {
		r.Data["caratteristiche-associate"] = []interface{}{}
	}

	// Competenza abilità — normalizza enum
	if abil, ok := r.Data["competenza-abilità"].([]interface{}); ok {
		normalized := []interface{}{}
		for _, a := range abil {
			as := strings.ToLower(fmt.Sprintf("%v", a))
			if norm, found := abilitaValide[as]; found {
				normalized = append(normalized, norm)
			}
		}
		r.Data["competenza-abilità"] = normalized
	} else {
		r.Data["competenza-abilità"] = []interface{}{}
	}

	// Competenza utensili default
	if _, ok := r.Data["competenza-utensili"].([]interface{}); !ok {
		r.Data["competenza-utensili"] = []interface{}{}
	}
}

// ============================================================================
// TALENTI
// ============================================================================

var categorieTalento = map[string]string{
	"origine": "Origine", "generale": "Generale",
	"dono epico": "Dono Epico", "epico": "Dono Epico",
}

func normalizeTalento(r *Result) {
	requireString(r, "nome")
	requireString(r, "descrizione")

	// Categoria
	if cat, ok := r.Data["categoria"].(string); ok {
		if norm, found := categorieTalento[strings.ToLower(cat)]; found {
			r.Data["categoria"] = norm
		} else {
			r.Data["categoria"] = "Generale" // default
		}
	} else {
		r.Data["categoria"] = "Generale"
	}

	// Ripetibile default
	setBoolDefault(r.Data, "ripetibile", false)

	// Prerequisiti default
	if _, ok := r.Data["prerequisiti"].([]interface{}); !ok {
		r.Data["prerequisiti"] = []interface{}{}
	}

	// Benefici default
	if _, ok := r.Data["benefici"].([]interface{}); !ok {
		r.Data["benefici"] = []interface{}{}
	}
}

// ============================================================================
// CONDIZIONI
// ============================================================================

var condizioniValide = map[string]string{
	"infatuato": "Infatuato", "paralizzato": "Paralizzato",
	"stordito": "Stordito", "spaventato": "Spaventato",
	"assordato": "Assordato", "esausto": "Esausto",
	"incapacitato": "Incapacitato", "pietrificato": "Pietrificato",
	"invisibile": "Invisibile", "avvelenato": "Avvelenato",
	"incendiato": "Incendiato", "elettrificato": "Elettrificato",
	"prono": "Prono", "afferrato": "Afferrato",
	"trattenuto": "Trattenuto", "privo di sensi": "Privo di sensi",
}

func normalizeCondizione(r *Result) {
	requireString(r, "descrizione")

	// nome → { categoria, tipo-di-condizione }
	if nomeMap, ok := r.Data["nome"].(map[string]interface{}); ok {
		if tipoCond, ok := nomeMap["tipo-di-condizione"].(string); ok {
			if norm, found := condizioniValide[strings.ToLower(tipoCond)]; found {
				nomeMap["tipo-di-condizione"] = norm
			}
		}
		nomeMap["categoria"] = "Condizione"
		r.Data["nome"] = nomeMap

		// Genera ID dal tipo-di-condizione se mancante
		if _, ok := r.Data["id"]; !ok {
			if tipoCond, ok := nomeMap["tipo-di-condizione"].(string); ok {
				r.Data["id"] = generateID(tipoCond)
			}
		}
	} else {
		// Il LLM potrebbe aver restituito "nome" come stringa
		if nomeStr, ok := r.Data["nome"].(string); ok {
			norm := ""
			if n, found := condizioniValide[strings.ToLower(nomeStr)]; found {
				norm = n
			} else {
				norm = nomeStr
			}
			r.Data["nome"] = map[string]interface{}{
				"categoria":          "Condizione",
				"tipo-di-condizione": norm,
			}
			if _, ok := r.Data["id"]; !ok {
				r.Data["id"] = generateID(norm)
			}
		}
	}

	// Effetto default
	if _, ok := r.Data["effetto"].([]interface{}); !ok {
		r.Data["effetto"] = []interface{}{}
	}
}

// ============================================================================
// MAESTRIE
// ============================================================================

func normalizeMaestria(r *Result) {
	requireString(r, "nome")
	requireString(r, "descrizione")

	// Armi default
	if _, ok := r.Data["armi"].([]interface{}); !ok {
		r.Data["armi"] = []interface{}{}
	}

	// Effetto default
	if _, ok := r.Data["effetto"]; !ok {
		r.Data["effetto"] = map[string]interface{}{}
	}
}

// ============================================================================
// OGGETTI
// ============================================================================

var tipiOggetto = map[string]string{
	"arma": "Arma", "armatura": "Armatura",
	"utensile":                     "Utensile",
	"attrezzatura da avventuriero": "Attrezzatura da Avventuriero",
	"attrezzatura":                 "Attrezzatura da Avventuriero",
	"focus incantesimo":            "Focus Incantesimo",
	"focus":                        "Focus Incantesimo",
	"cibo, bevanda o alloggio":     "Cibo Bevanda o Alloggio",
	"cibo bevanda o alloggio":      "Cibo Bevanda o Alloggio",
	"cibo":                         "Cibo Bevanda o Alloggio",
	"cavalcature o veicoli":        "Cavalcature o Veicoli",
	"cavalcatura":                  "Cavalcature o Veicoli",
	"veicolo":                      "Cavalcature o Veicoli",
}

var raritaValide = map[string]string{
	"nessuna": "Nessuna", "comune": "Comune",
	"non comune": "Non Comune", "raro": "Raro",
	"molto raro": "Molto Raro", "leggendario": "Leggendario",
	"artefatto": "Artefatto", "vario": "Vario",
}

func normalizeOggetto(r *Result) {
	requireString(r, "nome")

	// Tipo oggetto
	if tipo, ok := r.Data["tipo-oggetto"].(string); ok {
		if norm, found := tipiOggetto[strings.ToLower(tipo)]; found {
			r.Data["tipo-oggetto"] = norm
		} else {
			r.addError(fmt.Sprintf("tipo-oggetto non valido: %s", tipo))
		}
	} else {
		r.addError("campo 'tipo-oggetto' obbligatorio")
	}

	// Rarità
	if rarita, ok := r.Data["rarita"].(string); ok {
		if norm, found := raritaValide[strings.ToLower(rarita)]; found {
			r.Data["rarita"] = norm
		} else {
			r.Data["rarita"] = "Comune"
		}
	} else {
		r.Data["rarita"] = "Comune"
	}

	// Quantità default
	setIntDefault(r.Data, "quantita", 1)
}

// ============================================================================
// REGOLE
// ============================================================================

func normalizeRegola(r *Result) {
	requireString(r, "nome")
	requireString(r, "descrizione")
}

// ============================================================================
// HELPERS COMUNI
// ============================================================================

func normalizeGittata(dati map[string]interface{}) {
	gittata, ok := dati["gittata"].(map[string]interface{})
	if !ok {
		return
	}

	// Converti piedi in metri
	unita, _ := gittata["unità-di-misura"].(string)
	isPiedi := strings.ToLower(unita) == "ft" ||
		strings.ToLower(unita) == "piedi" ||
		strings.ToLower(unita) == "feet"

	if min, ok := toFloat(gittata["distanza-minima"]); ok {
		if isPiedi {
			gittata["distanza-minima"] = feetToMeters(min)
		} else {
			gittata["distanza-minima"] = int(min)
		}
	}
	if max, ok := toFloat(gittata["distanza-massima"]); ok {
		if isPiedi {
			gittata["distanza-massima"] = feetToMeters(max)
		} else {
			gittata["distanza-massima"] = int(max)
		}
	}

	if isPiedi {
		gittata["unità-di-misura"] = "m"
	} else if unita == "" {
		gittata["unità-di-misura"] = "m"
	}

	dati["gittata"] = gittata
}

func requireString(r *Result, field string) {
	val, ok := r.Data[field].(string)
	if !ok || strings.TrimSpace(val) == "" {
		r.addError(fmt.Sprintf("campo '%s' obbligatorio", field))
	}
}

func requireInt(r *Result, field string) {
	if _, ok := toInt(r.Data[field]); !ok {
		r.addError(fmt.Sprintf("campo '%s' deve essere un intero", field))
	}
}

func setBoolDefault(dati map[string]interface{}, field string, def bool) {
	if _, ok := dati[field].(bool); !ok {
		dati[field] = def
	}
}

func setIntDefault(dati map[string]interface{}, field string, def int) {
	if v, ok := toInt(dati[field]); ok {
		dati[field] = v
	} else {
		dati[field] = def
	}
}

func toInt(v interface{}) (int, bool) {
	switch val := v.(type) {
	case int:
		return val, true
	case int32:
		return int(val), true
	case int64:
		return int(val), true
	case float32:
		return int(val), true
	case float64:
		return int(val), true
	}
	return 0, false
}

func toFloat(v interface{}) (float64, bool) {
	switch val := v.(type) {
	case int:
		return float64(val), true
	case int32:
		return float64(val), true
	case int64:
		return float64(val), true
	case float32:
		return float64(val), true
	case float64:
		return val, true
	}
	return 0, false
}

func feetToMeters(feet float64) int {
	// Arrotonda al multiplo di 1.5 più vicino
	meters := feet * 0.3048
	rounded := float64(int(meters/1.5+0.5)) * 1.5
	return int(rounded)
}

func generateID(nome string) string {
	id := strings.ToLower(nome)
	replacements := [][2]string{
		{" ", "-"}, {"'", ""}, {"à", "a"}, {"è", "e"},
		{"é", "e"}, {"ì", "i"}, {"ò", "o"}, {"ù", "u"},
		{",", ""}, {".", ""}, {"(", ""}, {")", ""},
	}
	for _, r := range replacements {
		id = strings.ReplaceAll(id, r[0], r[1])
	}
	return id + "-dnd-2024"
}

func copyMap(m map[string]interface{}) map[string]interface{} {
	copy := make(map[string]interface{}, len(m))
	for k, v := range m {
		copy[k] = v
	}
	return copy
}
