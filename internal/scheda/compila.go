// Package scheda compila la scheda del personaggio in PDF: la mappa dei campi
// del modulo (campi.go) e la scrittura dei valori per chiave.
package scheda

import (
	"context"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"

	"quintaedizione.api/internal/pdf"
)

// Numeri della scheda: quante righe ha ogni tabella e quante caselle di slot
// spesi ha ogni livello di incantesimo.
const (
	RigheArmi        = 6
	RigheIncantesimi = 30
	RigheSintonia    = 3
)

// CaselleSlot: le caselle degli slot spesi per livello di incantesimo (1–9).
var CaselleSlot = [9]int{4, 3, 3, 3, 3, 2, 2, 1, 1}

var perChiave = func() map[string]CampoScheda {
	m := make(map[string]CampoScheda, len(Campi))
	for _, c := range Campi {
		m[c.Chiave] = c
	}
	return m
}()

// Campo restituisce il campo con quella chiave.
func Campo(chiave string) (CampoScheda, bool) {
	c, ok := perChiave[chiave]
	return c, ok
}

// Compila scrive in w la scheda con i campi indicati: valori ha per chiave
// la chiave del campo (CampoScheda.Chiave); per le caselle il valore è "true"
// o "false". I campi non indicati restano vuoti. Una chiave che la scheda non
// ha, o una casella con un valore diverso da vero e falso, è un errore: un
// refuso non deve finire in silenzio in una scheda incompleta.
func Compila(ctx context.Context, modulo io.ReadSeeker, w io.Writer, valori map[string]string) error {
	var sconosciute []string
	for chiave, valore := range valori {
		campo, ok := perChiave[chiave]
		if !ok {
			sconosciute = append(sconosciute, chiave)
			continue
		}
		if campo.Tipo == CampoCasella {
			if _, err := strconv.ParseBool(valore); err != nil {
				return fmt.Errorf("scheda.Compila: la casella %q vuole true o false, non %q", chiave, valore)
			}
		}
	}
	if len(sconosciute) > 0 {
		sort.Strings(sconosciute)
		return fmt.Errorf("scheda.Compila: chiavi che la scheda non ha: %s", strings.Join(sconosciute, ", "))
	}

	// senza valori la scheda è il modulo così com'è
	if len(valori) == 0 {
		if _, err := io.Copy(w, modulo); err != nil {
			return fmt.Errorf("scheda.Compila: %w", err)
		}
		return nil
	}

	// il modulo si compila per identificativo del campo: lo si ricava dal nome
	campi, err := pdf.CampiModulo(ctx, modulo)
	if err != nil {
		return fmt.Errorf("scheda.Compila: %w", err)
	}
	idPerNome := make(map[string]string, len(campi))
	for _, c := range campi {
		idPerNome[c.Nome] = c.ID
	}
	perID := make(map[string]string, len(valori))
	for chiave, valore := range valori {
		id, ok := idPerNome[perChiave[chiave].Nome]
		if !ok {
			return fmt.Errorf("scheda.Compila: il modulo non ha il campo %q (%s): la scheda è cambiata e la mappa va rifatta",
				perChiave[chiave].Nome, chiave)
		}
		perID[id] = valore
	}
	if _, err := modulo.Seek(0, io.SeekStart); err != nil {
		return fmt.Errorf("scheda.Compila: %w", err)
	}
	if err := pdf.CompilaModulo(ctx, modulo, w, perID); err != nil {
		return fmt.Errorf("scheda.Compila: %w", err)
	}
	return nil
}
