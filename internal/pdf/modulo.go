package pdf

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

// Tipi di campo di un modulo.
const (
	CampoTesto     = "testo"
	CampoData      = "data"
	CampoCasella   = "casella"
	CampoScelta    = "scelta"    // pulsanti di scelta o menu a tendina: un valore tra le opzioni
	CampoSelezione = "selezione" // elenco: uno o più valori tra le opzioni
)

// Campo descrive un campo di un modulo PDF.
type Campo struct {
	// ID è l'identificativo con cui il campo si compila (CompilaModulo)
	ID     string
	Nome   string
	Tipo   string
	Pagine []int
	// Valore: per le caselle "true"/"false"; per le selezioni multiple i
	// valori sono separati da una riga a capo
	Valore    string
	Opzioni   []string
	LunghMax  int
	Multiriga bool
	Bloccato  bool
}

func configurazione() *model.Configuration {
	conf := model.NewDefaultConfiguration()
	conf.ValidationMode = model.ValidationRelaxed
	return conf
}

// CampiModulo elenca i campi del modulo, nell'ordine delle pagine.
func CampiModulo(ctx context.Context, modulo io.ReadSeeker) ([]Campo, error) {
	gruppo, err := api.ExportForm(ctx, modulo, "", configurazione())
	if err != nil {
		return nil, fmt.Errorf("pdf.CampiModulo: %w", err)
	}
	var campi []Campo
	for _, f := range gruppo.Forms {
		for _, c := range f.TextFields {
			campi = append(campi, Campo{ID: c.ID, Nome: c.Name, Tipo: CampoTesto, Pagine: c.Pages, Valore: c.Value,
				LunghMax: c.MaxLen, Multiriga: c.Multiline, Bloccato: c.Locked})
		}
		for _, c := range f.DateFields {
			campi = append(campi, Campo{ID: c.ID, Nome: c.Name, Tipo: CampoData, Pagine: c.Pages, Valore: c.Value, Bloccato: c.Locked})
		}
		for _, c := range f.CheckBoxes {
			campi = append(campi, Campo{ID: c.ID, Nome: c.Name, Tipo: CampoCasella, Pagine: c.Pages,
				Valore: strconv.FormatBool(c.Value), Bloccato: c.Locked})
		}
		for _, c := range f.RadioButtonGroups {
			campi = append(campi, Campo{ID: c.ID, Nome: c.Name, Tipo: CampoScelta, Pagine: c.Pages, Valore: c.Value,
				Opzioni: c.Options, Bloccato: c.Locked})
		}
		for _, c := range f.ComboBoxes {
			campi = append(campi, Campo{ID: c.ID, Nome: c.Name, Tipo: CampoScelta, Pagine: c.Pages, Valore: c.Value,
				Opzioni: c.Options, Bloccato: c.Locked})
		}
		for _, c := range f.ListBoxes {
			campi = append(campi, Campo{ID: c.ID, Nome: c.Name, Tipo: CampoSelezione, Pagine: c.Pages,
				Valore: strings.Join(c.Values, "\n"), Opzioni: c.Options, Bloccato: c.Locked})
		}
	}
	pagina := func(c Campo) int {
		if len(c.Pagine) == 0 {
			return 0
		}
		return c.Pagine[0]
	}
	sort.SliceStable(campi, func(i, j int) bool { return pagina(campi[i]) < pagina(campi[j]) })
	return campi, nil
}

// CompilaModulo scrive in w il modulo con i campi compilati. valori ha per
// chiave l'ID del campo (Campo.ID); per le caselle il valore è "true" o
// "false", per le selezioni multiple i valori sono separati da una riga a
// capo. I campi non indicati restano come sono; un ID che il modulo non ha è
// un errore (un refuso nella mappatura non deve passare in silenzio).
func CompilaModulo(ctx context.Context, modulo io.ReadSeeker, w io.Writer, valori map[string]string) error {
	gruppo, err := api.ExportForm(ctx, modulo, "", configurazione())
	if err != nil {
		return fmt.Errorf("pdf.CompilaModulo: lettura dei campi: %w", err)
	}
	usati := map[string]bool{}
	valore := func(id string) (string, bool) {
		v, ok := valori[id]
		if ok {
			usati[id] = true
		}
		return v, ok
	}
	for i := range gruppo.Forms {
		f := &gruppo.Forms[i]
		for _, c := range f.TextFields {
			if v, ok := valore(c.ID); ok {
				c.Value = v
			}
		}
		for _, c := range f.DateFields {
			if v, ok := valore(c.ID); ok {
				c.Value = v
			}
		}
		for _, c := range f.CheckBoxes {
			if v, ok := valore(c.ID); ok {
				b, err := strconv.ParseBool(v)
				if err != nil {
					return fmt.Errorf("pdf.CompilaModulo: la casella %q vuole true o false, non %q", c.ID, v)
				}
				c.Value = b
			}
		}
		for _, c := range f.RadioButtonGroups {
			if v, ok := valore(c.ID); ok {
				c.Value = v
			}
		}
		for _, c := range f.ComboBoxes {
			if v, ok := valore(c.ID); ok {
				c.Value = v
			}
		}
		for _, c := range f.ListBoxes {
			if v, ok := valore(c.ID); ok {
				c.Values = nil
				if v != "" {
					c.Values = strings.Split(v, "\n")
				}
			}
		}
	}
	var sconosciuti []string
	for id := range valori {
		if !usati[id] {
			sconosciuti = append(sconosciuti, id)
		}
	}
	if len(sconosciuti) > 0 {
		sort.Strings(sconosciuti)
		return fmt.Errorf("pdf.CompilaModulo: campi che il modulo non ha: %s", strings.Join(sconosciuti, ", "))
	}
	dati, err := json.Marshal(gruppo)
	if err != nil {
		return fmt.Errorf("pdf.CompilaModulo: %w", err)
	}
	if _, err := modulo.Seek(0, io.SeekStart); err != nil {
		return fmt.Errorf("pdf.CompilaModulo: %w", err)
	}
	if err := api.FillForm(ctx, modulo, bytes.NewReader(dati), w, configurazione()); err != nil {
		return fmt.Errorf("pdf.CompilaModulo: %w", err)
	}
	return nil
}

// Unisci scrive in w i documenti uno dopo l'altro (es. la scheda compilata
// seguita dalle pagine supplementari).
func Unisci(ctx context.Context, w io.Writer, documenti ...io.ReadSeeker) error {
	if len(documenti) == 0 {
		return fmt.Errorf("pdf.Unisci: nessun documento")
	}
	if err := api.MergeRaw(ctx, documenti, w, false, configurazione()); err != nil {
		return fmt.Errorf("pdf.Unisci: %w", err)
	}
	return nil
}

// NumeroPagine conta le pagine di un documento.
func NumeroPagine(ctx context.Context, documento io.ReadSeeker) (int, error) {
	n, err := api.PageCount(ctx, documento, configurazione())
	if err != nil {
		return 0, fmt.Errorf("pdf.NumeroPagine: %w", err)
	}
	return n, nil
}
