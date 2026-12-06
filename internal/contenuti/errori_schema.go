package contenuti

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
)

// maxValoriElencati: quanti valori di un elenco chiuso riporta un messaggio.
const maxValoriElencati = 12

var reProprietaInPiu = regexp.MustCompile(`^property "(.+)" is unsupported$`)

// ErroriSchema riduce un errore di validazione contro uno schema dello
// swagger ai messaggi per l'utente, in italiano: "percorso: motivo" (solo il
// motivo se l'errore riguarda il documento intero). I vincoli che non hanno
// una traduzione conservano il motivo dato da kin-openapi.
func ErroriSchema(err error) []string {
	var out []string
	visti := map[string]bool{}
	raccogliErroriSchema(err, func(messaggio string) {
		if !visti[messaggio] {
			visti[messaggio] = true
			out = append(out, messaggio)
		}
	})
	return out
}

func raccogliErroriSchema(err error, aggiungi func(string)) {
	switch e := err.(type) {
	case nil:
	case openapi3.MultiError:
		for _, uno := range e {
			raccogliErroriSchema(uno, aggiungi)
		}
	case *openapi3.SchemaError:
		// allOf: valgono gli errori di ogni parte; oneOf: quelli dell'unica
		// forma provata (quella del discriminante), altrimenti non si può
		// dire quale forma l'utente intendesse
		rami := ramiDi(e.Origin)
		if len(rami) > 0 && (e.SchemaField == "allOf" || (e.SchemaField == "oneOf" && len(rami) == 1)) {
			raccogliErroriSchema(rami, aggiungi)
			return
		}
		messaggio := motivoErroreSchema(e)
		if percorso := strings.Join(e.JSONPointer(), "/"); percorso != "" {
			messaggio = percorso + ": " + messaggio
		}
		aggiungi(messaggio)
	default:
		if dentro := errors.Unwrap(err); dentro != nil {
			raccogliErroriSchema(dentro, aggiungi)
			return
		}
		testo := err.Error()
		if i := strings.Index(testo, "\nSchema:"); i > 0 {
			testo = testo[:i]
		}
		aggiungi(testo)
	}
}

// ramiDi restituisce gli errori delle forme di un oneOf o delle parti di un
// allOf, che kin-openapi avvolge nell'origine dell'errore.
func ramiDi(origine error) openapi3.MultiError {
	for i := 0; origine != nil && i < 4; i++ {
		if molti, ok := origine.(openapi3.MultiError); ok {
			return molti
		}
		origine = errors.Unwrap(origine)
	}
	return nil
}

var tipiSchemaInItaliano = map[string]string{
	openapi3.TypeString:  "un testo",
	openapi3.TypeInteger: "un numero intero",
	openapi3.TypeNumber:  "un numero",
	openapi3.TypeBoolean: "vero o falso",
	openapi3.TypeArray:   "un elenco",
	openapi3.TypeObject:  "un oggetto",
}

func motivoErroreSchema(e *openapi3.SchemaError) string {
	s := e.Schema
	if s == nil {
		return e.Reason
	}
	switch e.SchemaField {
	case "required":
		return "manca, è obbligatoria"
	case "properties":
		// il nome della proprietà in più sta nel solo motivo, non nel percorso
		if m := reProprietaInPiu.FindStringSubmatch(e.Reason); m != nil {
			return fmt.Sprintf("la proprietà %q non è ammessa", m[1])
		}
		return "proprietà non ammessa"
	case "enum":
		valori := make([]string, 0, len(s.Enum))
		for _, v := range s.Enum {
			valori = append(valori, fmt.Sprint(v))
		}
		if len(valori) > maxValoriElencati {
			valori = append(valori[:maxValoriElencati], "…")
		}
		return "valore fuori elenco; ammessi: " + strings.Join(valori, ", ")
	case "minimum":
		if s.Min != nil {
			return fmt.Sprintf("il valore deve essere almeno %g", *s.Min)
		}
	case "maximum":
		if s.Max != nil {
			return fmt.Sprintf("il valore deve essere al massimo %g", *s.Max)
		}
	case "exclusiveMinimum":
		if s.Min != nil {
			return fmt.Sprintf("il valore deve essere maggiore di %g", *s.Min)
		}
	case "exclusiveMaximum":
		if s.Max != nil {
			return fmt.Sprintf("il valore deve essere minore di %g", *s.Max)
		}
	case "minLength":
		if s.MinLength == 1 {
			return "il testo non può essere vuoto"
		}
		return fmt.Sprintf("il testo deve avere almeno %d caratteri", s.MinLength)
	case "maxLength":
		if s.MaxLength != nil {
			return fmt.Sprintf("il testo può avere al massimo %d caratteri", *s.MaxLength)
		}
	case "minItems":
		if s.MinItems == 1 {
			return "l'elenco deve avere almeno una voce"
		}
		return fmt.Sprintf("l'elenco deve avere almeno %d voci", s.MinItems)
	case "maxItems":
		if s.MaxItems != nil {
			return fmt.Sprintf("l'elenco può avere al massimo %d voci", *s.MaxItems)
		}
	case "uniqueItems":
		return "l'elenco ha voci ripetute"
	case "pattern":
		return "il testo non ha il formato richiesto"
	case "nullable":
		return "il valore non può essere nullo"
	case "type":
		if s.Type != nil {
			for _, tipo := range s.Type.Slice() {
				if testo, ok := tipiSchemaInItaliano[tipo]; ok {
					return "il valore deve essere " + testo
				}
			}
		}
	case "oneOf":
		if errors.Is(e.Origin, openapi3.ErrOneOfConflict) {
			return "il valore corrisponde a più di una delle forme ammesse"
		}
		return "il valore non corrisponde a nessuna delle forme ammesse"
	case "anyOf":
		return "il valore non corrisponde a nessuna delle forme ammesse"
	case "discriminator":
		return "manca o non è valido il campo che dice di quale forma si tratta"
	}
	return e.Reason
}
