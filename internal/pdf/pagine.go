package pdf

import (
	"bytes"
	"fmt"

	"github.com/go-pdf/fpdf"
)

// Pagine è un documento nuovo, disegnato da zero: A4 verticale, misure in
// millimetri. Il testo è in italiano con i caratteri standard del PDF: Testo
// converte le lettere accentate nella codifica che quei caratteri vogliono.
type Pagine struct {
	*fpdf.Fpdf
	traduci func(string) string
}

// NuovePagine apre un documento vuoto con i margini indicati (in mm).
func NuovePagine(margine float64) *Pagine {
	doc := fpdf.New("P", "mm", "A4", "")
	doc.SetMargins(margine, margine, margine)
	doc.SetAutoPageBreak(true, margine)
	return &Pagine{Fpdf: doc, traduci: doc.UnicodeTranslatorFromDescriptor("")}
}

// Testo prepara una stringa UTF-8 per i metodi di scrittura di fpdf (Cell,
// MultiCell, Write...).
func (p *Pagine) Testo(s string) string {
	return p.traduci(s)
}

// Bytes chiude il documento e ne restituisce il contenuto.
func (p *Pagine) Bytes() ([]byte, error) {
	var buf bytes.Buffer
	if err := p.Output(&buf); err != nil {
		return nil, fmt.Errorf("pdf.Pagine: %w", err)
	}
	return buf.Bytes(), nil
}
