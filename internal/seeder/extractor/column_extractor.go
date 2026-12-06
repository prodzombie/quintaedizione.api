package extractor

import (
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/ledongthuc/pdf"
)

// ColumnConfig contiene la configurazione per l'estrazione a colonne
type ColumnConfig struct {
	Threshold        float64 // soglia X per separare colonne (0.5 = metà pagina)
	YTolerance       float64 // tolleranza Y per raggruppare elementi sulla stessa riga
	HeadingFontRatio float64 // rapporto font heading/corpo per rilevare titoli
}

// DefaultColumnConfig restituisce la configurazione di default
func DefaultColumnConfig() ColumnConfig {
	return ColumnConfig{
		Threshold:        0.5,
		YTolerance:       2.0,
		HeadingFontRatio: 1.2,
	}
}

// textLine rappresenta una riga di testo con metadati
type textLine struct {
	Y           float64
	AvgFontSize float64
	Text        string
}

// ExtractAndSegment estrae il testo dal PDF rispettando il layout a colonne
// e produce direttamente le sezioni rilevando i titoli tramite font size.
func (e *PDFExtractor) ExtractAndSegment(path string) ([]Sezione, error) {
	cfg := DefaultColumnConfig()

	f, r, err := pdf.Open(path)
	if err != nil {
		return nil, fmt.Errorf("ExtractAndSegment: impossibile aprire il PDF: %w", err)
	}
	defer f.Close()

	var sezioni []Sezione
	var currentSezione *Sezione

	totalPages := r.NumPage()

	for pageNum := 1; pageNum <= totalPages; pageNum++ {
		page := r.Page(pageNum)
		if page.V.IsNull() {
			continue
		}

		content := page.Content()
		if len(content.Text) == 0 {
			continue
		}

		// Filtra elementi vuoti
		var elements []pdf.Text
		for _, t := range content.Text {
			if strings.TrimSpace(t.S) != "" {
				elements = append(elements, t)
			}
		}

		if len(elements) == 0 {
			continue
		}

		// Calcola la larghezza della pagina dal max X
		pageWidth := 0.0
		for _, t := range elements {
			if t.X > pageWidth {
				pageWidth = t.X
			}
		}

		// Riordina gli elementi rispettando le colonne
		var orderedElements []pdf.Text
		if detectColumns(elements, pageWidth) {
			// Separa in colonna sinistra e destra
			var left, right []pdf.Text
			threshold := pageWidth * cfg.Threshold

			for _, t := range elements {
				if t.X < threshold {
					left = append(left, t)
				} else {
					right = append(right, t)
				}
			}

			// Ordina per Y decrescente (alto → basso nel PDF)
			sort.Slice(left, func(i, j int) bool {
				return left[i].Y > left[j].Y
			})
			sort.Slice(right, func(i, j int) bool {
				return right[i].Y > right[j].Y
			})

			orderedElements = append(left, right...)
		} else {
			// Pagina a colonna singola: ordina per Y decrescente
			sort.Slice(elements, func(i, j int) bool {
				return elements[i].Y > elements[j].Y
			})
			orderedElements = elements
		}

		// Raggruppa in righe
		lines := groupIntoLines(orderedElements, cfg.YTolerance)

		// Calcola la mediana del font size (= corpo del testo)
		medianFont := calcMedianFontSize(lines)
		headingThreshold := medianFont * cfg.HeadingFontRatio

		// Processa le righe: rileva heading e costruisci sezioni
		for _, line := range lines {
			isHeading := line.AvgFontSize >= headingThreshold && strings.TrimSpace(line.Text) != ""

			if isHeading {
				// Chiudi la sezione corrente
				if currentSezione != nil {
					sezioni = append(sezioni, *currentSezione)
				}

				// Inizia una nuova sezione
				heading := strings.TrimSpace(line.Text)
				currentSezione = &Sezione{
					Tipo:   classifyHeading(heading),
					Testo:  heading + "\n",
					Pagina: pageNum,
				}
			} else {
				// Aggiungi al testo della sezione corrente
				if currentSezione == nil {
					// Testo prima del primo heading: crea sezione generica
					currentSezione = &Sezione{
						Tipo:   SezioneRegola,
						Testo:  "",
						Pagina: pageNum,
					}
				}
				currentSezione.Testo += line.Text + "\n"
			}
		}
	}

	// Chiudi l'ultima sezione
	if currentSezione != nil {
		sezioni = append(sezioni, *currentSezione)
	}

	if len(sezioni) == 0 {
		return nil, fmt.Errorf("ExtractAndSegment: nessuna sezione trovata nel PDF")
	}

	return sezioni, nil
}

// detectColumns analizza la distribuzione X degli elementi per determinare
// se la pagina ha un layout a due colonne.
func detectColumns(elements []pdf.Text, pageWidth float64) bool {
	if pageWidth <= 0 {
		return false
	}

	const numBins = 20
	bins := make([]int, numBins)

	for _, t := range elements {
		binIdx := int(t.X / pageWidth * float64(numBins))
		if binIdx >= numBins {
			binIdx = numBins - 1
		}
		if binIdx < 0 {
			binIdx = 0
		}
		bins[binIdx]++
	}

	// Verifica se i bin centrali (40%-60%) sono vuoti
	centerStart := numBins * 4 / 10
	centerEnd := numBins * 6 / 10
	centerEmpty := true

	for i := centerStart; i < centerEnd; i++ {
		if bins[i] > 0 {
			centerEmpty = false
			break
		}
	}

	// Verifica che ci sia contenuto su entrambi i lati
	hasLeft := false
	hasRight := false

	for i := 0; i < centerStart; i++ {
		if bins[i] > 0 {
			hasLeft = true
			break
		}
	}

	for i := centerEnd; i < numBins; i++ {
		if bins[i] > 0 {
			hasRight = true
			break
		}
	}

	return centerEmpty && hasLeft && hasRight
}

// groupIntoLines raggruppa gli elementi di testo in righe basandosi
// sulla prossimità della coordinata Y.
func groupIntoLines(elements []pdf.Text, yTolerance float64) []textLine {
	if len(elements) == 0 {
		return nil
	}

	var lines []textLine
	var currentGroup []pdf.Text
	currentY := elements[0].Y

	for _, el := range elements {
		if math.Abs(el.Y-currentY) <= yTolerance {
			currentGroup = append(currentGroup, el)
		} else {
			// Chiudi il gruppo corrente
			if len(currentGroup) > 0 {
				lines = append(lines, buildTextLine(currentGroup))
			}
			currentGroup = []pdf.Text{el}
			currentY = el.Y
		}
	}

	// Ultimo gruppo
	if len(currentGroup) > 0 {
		lines = append(lines, buildTextLine(currentGroup))
	}

	return lines
}

// buildTextLine costruisce una textLine da un gruppo di elementi sulla stessa riga.
func buildTextLine(group []pdf.Text) textLine {
	// Ordina per X (sinistra → destra)
	sort.Slice(group, func(i, j int) bool {
		return group[i].X < group[j].X
	})

	var sb strings.Builder
	var totalFontSize float64

	for i, t := range group {
		if i > 0 {
			// Aggiungi spazio se c'è distanza tra gli elementi
			sb.WriteString(" ")
		}
		sb.WriteString(t.S)
		totalFontSize += t.FontSize
	}

	avgFontSize := totalFontSize / float64(len(group))

	return textLine{
		Y:           group[0].Y,
		AvgFontSize: avgFontSize,
		Text:        sb.String(),
	}
}

// calcMedianFontSize calcola la mediana delle dimensioni font tra tutte le righe.
func calcMedianFontSize(lines []textLine) float64 {
	if len(lines) == 0 {
		return 12.0
	}

	sizes := make([]float64, 0, len(lines))
	for _, l := range lines {
		if l.AvgFontSize > 0 {
			sizes = append(sizes, l.AvgFontSize)
		}
	}

	if len(sizes) == 0 {
		return 12.0
	}

	sort.Float64s(sizes)
	mid := len(sizes) / 2

	if len(sizes)%2 == 0 {
		return (sizes[mid-1] + sizes[mid]) / 2.0
	}
	return sizes[mid]
}

// classifyHeading determina il tipo di sezione in base al testo del titolo.
func classifyHeading(heading string) SezioneType {
	lower := strings.ToLower(heading)

	// Incantesimi
	incantesimoKeywords := []string{"incantesim", "magia", "trucchett"}
	for _, kw := range incantesimoKeywords {
		if strings.Contains(lower, kw) {
			return SezioneIncantesimo
		}
	}
	if reIncantesimoScuolaLivello.MatchString(heading) || reIncantesimoTrucchetto.MatchString(heading) {
		return SezioneIncantesimo
	}

	// Mostri
	mostroKeywords := []string{"mostro", "creatura", "bestia", "drago", "non mort"}
	for _, kw := range mostroKeywords {
		if strings.Contains(lower, kw) {
			return SezioneMostro
		}
	}
	if reMostroTipoTaglia.MatchString(heading) {
		return SezioneMostro
	}

	// Classi
	classeKeywords := []string{
		"classe", "guerriero", "mago", "ladro", "chierico",
		"barbaro", "bardo", "druido", "monaco", "paladino",
		"ranger", "stregone", "warlock",
	}
	for _, kw := range classeKeywords {
		if strings.Contains(lower, kw) {
			return SezioneClasse
		}
	}

	// Specie
	specieKeywords := []string{"specie", "razza", "elfo", "nano", "umano", "halfling", "tiefling"}
	for _, kw := range specieKeywords {
		if strings.Contains(lower, kw) {
			return SezioneSpecie
		}
	}

	// Default
	return SezioneRegola
}