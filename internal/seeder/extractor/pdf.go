package extractor

import (
	"fmt"
	"log"
	"regexp"
	"strconv"
	"strings"

	"github.com/ledongthuc/pdf"
)

// PageContent rappresenta il testo estratto da una pagina del PDF
type PageContent struct {
	PageNumber int
	Text       string
}

// PDFExtractor estrae testo dal PDF
type PDFExtractor struct {
	// DebugPages: se > 0 stampa il testo grezzo delle prime N pagine
	DebugPages int
}

// added v2
//type PDFExtractor struct {
    //DebugPages int
    //ColumnCfg  ColumnConfig
//}

func NewPDFExtractor() *PDFExtractor {
	return &PDFExtractor{}
}

// added v2
//func NewPDFExtractor() *PDFExtractor {
//    return &PDFExtractor{
//        ColumnCfg: DefaultColumnConfig(),
//    }
//}

// ExtractAll estrae tutto il testo pagina per pagina
func (e *PDFExtractor) ExtractAll(path string) ([]PageContent, error) {
	f, r, err := pdf.Open(path)
	if err != nil {
		return nil, fmt.Errorf("ExtractAll open: %w", err)
	}
	defer f.Close()

	totalPages := r.NumPage()
	pages := make([]PageContent, 0, totalPages)

	for i := 1; i <= totalPages; i++ {
		text, err := extractPageText(r, i)
		if err != nil {
			continue
		}
		if strings.TrimSpace(text) == "" {
			continue
		}

		if e.DebugPages > 0 && i <= e.DebugPages {
			log.Printf("=== DEBUG PAGINA %d ===\n%s\n=== FINE PAGINA %d ===",
				i, text, i)
		}

		pages = append(pages, PageContent{
			PageNumber: i,
			Text:       text,
		})
	}

	return pages, nil
}

// ExtractRange estrae un range di pagine specifico
func (e *PDFExtractor) ExtractRange(path string, from, to int) ([]PageContent, error) {
	f, r, err := pdf.Open(path)
	if err != nil {
		return nil, fmt.Errorf("ExtractRange open: %w", err)
	}
	defer f.Close()

	total := r.NumPage()
	if to > total {
		to = total
	}

	pages := make([]PageContent, 0, to-from+1)
	for i := from; i <= to; i++ {
		text, err := extractPageText(r, i)
		if err != nil {
			continue
		}
		pages = append(pages, PageContent{
			PageNumber: i,
			Text:       text,
		})
	}

	return pages, nil
}

func extractPageText(r *pdf.Reader, pageNum int) (string, error) {
	page := r.Page(pageNum)
	if page.V.IsNull() {
		return "", fmt.Errorf("pagina %d non valida", pageNum)
	}
	texts, err := page.GetPlainText(nil)
	if err != nil {
		return "", fmt.Errorf("pagina %d GetPlainText: %w", pageNum, err)
	}
	return texts, nil
}

// ChunkPages raggruppa le pagine in chunk da N pagine
func ChunkPages(pages []PageContent, chunkSize int) [][]PageContent {
	var chunks [][]PageContent
	for i := 0; i < len(pages); i += chunkSize {
		end := i + chunkSize
		if end > len(pages) {
			end = len(pages)
		}
		chunks = append(chunks, pages[i:end])
	}
	return chunks
}

// MergePageTexts unisce il testo di più pagine
func MergePageTexts(pages []PageContent) string {
	var sb strings.Builder
	for _, p := range pages {
		sb.WriteString(fmt.Sprintf("\n\n--- PAGINA %d ---\n\n", p.PageNumber))
		sb.WriteString(p.Text)
	}
	return sb.String()
}

// ============================================================================
// SEZIONI
// ============================================================================

type SezioneType string

const (
	SezioneMostro      SezioneType = "mostro"
	SezioneIncantesimo SezioneType = "incantesimo"
	SezioneClasse      SezioneType = "classe"
	SezioneSpecie      SezioneType = "specie"
	SezioneRegola      SezioneType = "regola"
	SezioneTabella     SezioneType = "tabella"
	SezioneIgnora      SezioneType = "ignora"
)

type Sezione struct {
	Tipo   SezioneType
	Testo  string
	Pagina int
}

// Segmenta il PDF in sezioni per tipo.
//
// Il PDF SRD italiano è a doppia colonna — pdfplumber mescola le righe
// delle due colonne. Il nome del mostro/incantesimo (colonna sinistra)
// appare 1-3 righe PRIMA della riga tipo+taglia/scuola+livello che
// fa scattare il riconoscimento della sezione.
//
// Per garantire che il nome sia incluso nel testo della sezione,
// teniamo un buffer delle ultime N righe e le preponiamo alla nuova sezione.											 
// lineaConMeta contiene una riga con il suo tipo identificato e la pagina
type lineaConMeta struct {
	testo  string
	pagina int
	tipo   SezioneType // "" se non è un header
}

// Segmenta il PDF in sezioni per tipo.
//
// Il PDF SRD italiano è a doppia colonna: pdfplumber mescola le righe
// delle due colonne. Il nome del mostro/incantesimo (colonna sinistra)
// appare tipicamente 2-4 righe PRIMA della riga tipo+taglia o scuola+livello
// che fa scattare il riconoscimento della sezione.
//
// Strategia a due passate:
//   1. Raccogli tutte le righe con i loro metadati (tipo, pagina)
//   2. Per ogni header trovato, risali di N righe per includere il nome									   
func (e *PDFExtractor) Segmenta(pages []PageContent) []Sezione {
	// Passata 1: raccoglie TUTTE le righe con metadati
	// Passa la riga precedente reale a classificaLinea
	var tuteLeRighe []lineaConMeta
	prevLine := ""
	for _, page := range pages {
		for _, line := range strings.Split(page.Text, "\n") {
			tipo := classificaLinea(line, prevLine)
			tuteLeRighe = append(tuteLeRighe, lineaConMeta{
				testo:  line,
				pagina: page.PageNumber,
				tipo:   tipo,
			})
			if strings.TrimSpace(line) != "" {
				prevLine = line
			}
		}
	}

	// Trova gli indici degli header
	type headerInfo struct {
		idx    int
		tipo   SezioneType
		pagina int
	}
	var headers []headerInfo
	for i, r := range tuteLeRighe {
		if r.tipo != "" && r.tipo != SezioneIgnora {
			headers = append(headers, headerInfo{
				idx:    i,
				tipo:   r.tipo,
				pagina: r.pagina,
			})
		}
	}

	if len(headers) == 0 {
		log.Printf("Segmentazione: nessun header trovato — verifica i pattern di riconoscimento")
		return nil
	}

	// Passata 2: costruisce le sezioni.
	//
	// Il PDF è a doppia colonna: il nome del mostro/incantesimo (colonna sx)
	// appare N righe PRIMA della riga tipo+taglia (che fa scattare il riconoscimento).
	// N varia da mostro a mostro (1-10 righe) quindi non usiamo un lookback fisso.
	//
	// Strategia: per ogni sezione, l\'inizio è determinato da:
	//   - La fine della sezione precedente (headers[i-1].idx)
	//   - oppure 0 se è la prima sezione
	// Così ogni nome di mostro/incantesimo tra due header è incluso nella sezione
	// che inizia con il secondo header.
	sezioni := make([]Sezione, 0, len(headers))
	for i, h := range headers {
		// Inizio: subito dopo la fine della sezione precedente
		// = indice dell\'header precedente (la sezione precedente inizia lì)
		startIdx := 0
		if i > 0 {
			startIdx = headers[i-1].idx
		}

		// Fine: indice del prossimo header (escluso)
		endIdx := len(tuteLeRighe)
		if i+1 < len(headers) {
			endIdx = headers[i+1].idx
		}

		// Costruisci il testo della sezione
		var sb strings.Builder
		for _, r := range tuteLeRighe[startIdx:endIdx] {
			sb.WriteString(r.testo)
			sb.WriteByte('\n')
		}

		testo := sb.String()
		if strings.TrimSpace(testo) == "" {
			continue
		}

		sezioni = append(sezioni, Sezione{
			Tipo:   h.tipo,
			Testo:  testo,
			Pagina: h.pagina,
		})
	}

	log.Printf("Segmentazione completata: %d sezioni", len(sezioni))
	contaTipi(sezioni)
	return sezioni
}

func contaTipi(sezioni []Sezione) {
	contatori := map[SezioneType]int{}
	for _, s := range sezioni {
		contatori[s.Tipo]++
	}
	for tipo, count := range contatori {
		log.Printf("  Tipo '%s': %d sezioni", tipo, count)
	}
}

// ============================================================================
// PATTERN REALI DAL PDF SRD 5.2.1 ITALIANO
//
// Struttura INCANTESIMO (da analisi PDF reale):
//   Riga 1: "Nome Incantesimo"
//   Riga 2: "Scuola di Nº livello (classi)" — es: "Evocazione di 6º livello (mago, stregone)"
//        o: "Scuola di N° livello (classi)"
//        o: "Trucchetto di Scuola (classi)"
//   Riga 3: "Tempo di lancio: azione"
//   Riga 4: "Gittata: 45 metri"
//   Riga 5: "Componenti: V, S, M (descrizione)"
//   Riga 6: "Durata: istantanea"
//
// Struttura MOSTRO (da analisi PDF reale):
//   Riga 1: "Nome Mostro"  (o nome preceduto da titolo sezione)
//   Riga 2: "Tipo Taglia (sottotipo), allineamento"
//            es: "Umanoide Medio o Piccolo, neutrale"
//            es: "Folletto Medio (goblinoide), caotico malvagio"
//   Riga 3: "CA 12 Iniziativa +1 (11)"
//   Riga 4: "PF 32 (5d8 + 10)"
//   Riga 5: "Velocità 9 m"
//   Riga 6: "MOD SALV MOD SALV MOD SALV"
//   Riga 7: "For 15 +2 +2 Des 12 +1 +1 Cos 14 +2 +2"
//   Riga 8: "Int 10 +0 +0 sag 10 +0 +0 Car 11 +0 +0"
//   ...
//   "GS 1/2 (PE 100; BC +2)"
// ============================================================================

var (
	// INCANTESIMO: "Scuola di Nº livello (classi)"
	// es: "Evocazione di 6º livello (mago, stregone)"
	//     "Abiurazione di 1º livello (mago, stregone)"
	reIncantesimoScuolaLivello = regexp.MustCompile(
		`(?i)^(Abiurazione|Divinazione|Evocazione|Invocazione|Necromamzia|Necromanzia|Illusionismo|Trasmutazione|Transmutazione|Incantamento)\s+di\s+(\d+)[°º]\s+livello`,
	)

	// INCANTESIMO trucchetto: "Trucchetto di Scuola (classi)"
	// es: "Trucchetto di Trasmutazione (druido)"
	reIncantesimoTrucchetto = regexp.MustCompile(
		`(?i)^Trucchetto\s+di\s+(Abiurazione|Divinazione|Evocazione|Invocazione|Necromamzia|Necromanzia|Illusionismo|Trasmutazione|Transmutazione|Incantamento)`,
	)

	// MOSTRO riga tipo+taglia: "Tipo Taglia (sottotipo), allineamento"
	// es: "Umanoide Medio o Piccolo, neutrale"
	//     "Folletto Medio (goblinoide), caotico malvagio"
	//     "Bestia Piccola, non allineata"
	reMostroTipoTaglia = regexp.MustCompile(
		`(?i)^(Aberrazione|Bestia|Celestiale|Costrutto|Drago|Elementale|Folletto|Gigante|Umanoide|Mostruosit[aà]|Demone|Diavolo|Pianta|Non\s+Morto|Melma)\s+(Minuscol[ao]|Piccol[ao]|Medi[ao]|Grande|Enorme|Gargantues[ca]o?)`,
	)

	// MOSTRO CA line: "CA 12 Iniziativa +1 (11)"
	reMostroCA = regexp.MustCompile(
		`(?i)^CA\s+\d+\s+Iniziativa`,
	)

	// MOSTRO GS line: "GS 1/2 (PE 100; BC +2)" o "GS 3 (PE 700; BC +2)"
	reMostroGS = regexp.MustCompile(
		`(?i)^GS\s+\d+(?:/\d+)?\s*\(PE`,
	)

	// Stat block mostro — regex per estrazione dati
	reCA            = regexp.MustCompile(`(?i)^CA\s+(\d+)`)
	rePF            = regexp.MustCompile(`(?i)^PF\s+(\d+)\s*\(([^)]+)\)`)
	reVelocita      = regexp.MustCompile(`(?i)^Velocità\s+(\d+)\s*m`)
	reGS            = regexp.MustCompile(`(?i)^GS\s+(\d+(?:/\d+)?)\s*\(PE\s+([^;]+);\s*BC\s*\+(\d+)\)`)
	reStatsRiga     = regexp.MustCompile(
		`(?i)(For|Des|Cos|Int|sag|Car)\s+(\d+)\s+([+-]\d+)\s+([+-]\d+)`,
	)
	reSensi         = regexp.MustCompile(`(?i)^Sensi\s+(.+)`)
	reLingue        = regexp.MustCompile(`(?i)^Lingue\s+(.+)`)
	reAbilita       = regexp.MustCompile(`(?i)^Abilità\s+(.+)`)
	reAttrezzatura  = regexp.MustCompile(`(?i)^Attrezzatura\s+(.+)`)

	// Incantesimo — regex per estrazione header
	reTempoLancio   = regexp.MustCompile(`(?i)^Tempo\s+di\s+lancio:\s*(.+)`)
	reGittata       = regexp.MustCompile(`(?i)^Gittata:\s*(.+)`)
	reComponenti    = regexp.MustCompile(`(?i)^Componenti:\s*(.+)`)
	reDurata        = regexp.MustCompile(`(?i)^Durata:\s*(.+)`)
	reGittataMetri  = regexp.MustCompile(`(\d+)\s*metri`)
	reGittaraSelf   = regexp.MustCompile(`(?i)^(incantatore|sé stesso|se stesso)$`)
	reGittaraContatto = regexp.MustCompile(`(?i)^contatto$`)

	// Classi in italiano (header sezione)
	reClasseHeader = regexp.MustCompile(
		`(?i)^(Barbaro|Bardo|Chierico|Druido|Guerriero|Monaco|Paladino|Ranger|Ladro|Stregone|Warlock|Mago|Artificiere)$`,
	)

	// Specie in italiano
	reSpecieHeader = regexp.MustCompile(
		`(?i)^(Draconico|Nano|Elfo|Gnomo|Halfling|Umano|Tiefling|Mezzanno|Mezzorco)$`,
	)
)

// classificaLinea riconosce l'inizio di una nuova entità
func classificaLinea(line, prevLine string) SezioneType {
	line = strings.TrimSpace(line)
	if line == "" {
		return SezioneIgnora
	}

	// Prima controlla incantesimi — pattern molto specifici
	if isIncantesimoHeader(line) {
		return SezioneIncantesimo
	}
	// Poi mostri — "Tipo Taglia" sulla stessa riga
	if isMostroHeader(line) {
		return SezioneMostro
	}
	// Classi
	if isClasseHeader(line) {
		return SezioneClasse
	}
	// Specie
	if isSpecieHeader(line) {
		return SezioneSpecie
	}

	return ""
}

// isIncantesimoHeader riconosce l'header di un incantesimo
// Pattern reali dal PDF:
//   "Evocazione di 6º livello (mago, stregone)"
//   "Trucchetto di Trasmutazione (druido)"
func isIncantesimoHeader(line string) bool {
	return reIncantesimoScuolaLivello.MatchString(line) ||
		reIncantesimoTrucchetto.MatchString(line)
}

// isMostroHeader riconosce la riga tipo+taglia del mostro
// Pattern reale: "Umanoide Medio o Piccolo, neutrale"
// oppure la riga CA: "CA 12 Iniziativa +1 (11)"
func isMostroHeader(line string) bool {
	return reMostroTipoTaglia.MatchString(line)
}

func isClasseHeader(line string) bool {
	return reClasseHeader.MatchString(line)
}

func isSpecieHeader(line string) bool {
	return reSpecieHeader.MatchString(line)
}

// ============================================================================
// ParseStatBlock — estrae dati strutturati dal testo dello stat block
// ============================================================================

func ParseStatBlock(testo string) map[string]interface{} {
	result := map[string]interface{}{
		"documentazione-di-riferimento": "DND 2024",
	}

	lines := strings.Split(testo, "\n")

	// Cerca nome mostro (prima riga non vuota prima del tipo+taglia)
	for i, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		// La riga tipo+taglia identifica il mostro — la riga precedente è il nome
		if reMostroTipoTaglia.MatchString(line) {
			// Risali per trovare il nome
			for j := i - 1; j >= 0; j-- {
				nome := strings.TrimSpace(lines[j])
				if nome != "" && !isSezioneHeader(nome) {
					result["nome"] = nome
					break
				}
			}
			// Estrai tipo e taglia dalla riga corrente
			m := reMostroTipoTaglia.FindStringSubmatch(line)
			if len(m) > 2 {
				result["tipo-creatura"] = normalizzaTipoCreatura(m[1])
				result["taglia"] = normalizzaTaglia(m[2])
			}
			// Estrai allineamento (dopo la virgola)
			if idx := strings.Index(line, ","); idx != -1 {
				allineamento := strings.TrimSpace(line[idx+1:])
				// Rimuovi eventuali testi extra (dalla doppia colonna)
				allineamento = strings.Split(allineamento, " CA ")[0]
				allineamento = strings.TrimSpace(allineamento)
				if allineamento != "" {
					result["allineamento"] = allineamento
				}
			}
			break
		}
	}

	// Scorri tutte le righe per estrarre i dati dello stat block
	for _, line := range lines {
		line = strings.TrimSpace(line)

		// CA
		if m := reCA.FindStringSubmatch(line); len(m) > 1 && result["classe-armatura"] == nil {
			if ca, err := strconv.Atoi(m[1]); err == nil {
				result["classe-armatura"] = ca
			}
		}

		// PF
		if m := rePF.FindStringSubmatch(line); len(m) > 1 && result["punti-ferita"] == nil {
			if pf, err := strconv.Atoi(m[1]); err == nil {
				result["punti-ferita"] = pf
				result["dadi-pf"] = m[2]
			}
		}

		// Velocità
		if m := reVelocita.FindStringSubmatch(line); len(m) > 1 && result["velocità"] == nil {
			if vel, err := strconv.Atoi(m[1]); err == nil {
				result["velocità"] = []map[string]interface{}{
					{"tipo": "Corsa", "valore": vel, "unità-di-misura": "m"},
				}
			}
		}

		// GS, PE, BC
		if m := reGS.FindStringSubmatch(line); len(m) > 3 && result["grado-sfida"] == nil {
			gs := parseGS(m[1])
			result["grado-sfida"] = gs
			// PE
			peStr := strings.ReplaceAll(m[2], ".", "")
			peStr = strings.ReplaceAll(peStr, " ", "")
			if pe, err := strconv.Atoi(peStr); err == nil {
				result["punti-esperienza"] = []map[string]interface{}{
					{"valore": pe},
				}
			}
			// BC (bonus competenza dal GS)
			result["bonus-competenza"] = gsToBonusCompetenza(gs)
		}

		// Caratteristiche — "For 15 +2 +2 Des 12 +1 +1 Cos 14 +2 +2"
		// La riga può contenere più caratteristiche
		matches := reStatsRiga.FindAllStringSubmatch(line, -1)
		if len(matches) > 0 {
			if result["caratteristiche"] == nil {
				result["caratteristiche"] = []map[string]interface{}{}
			}
			existing := result["caratteristiche"].([]map[string]interface{})
			for _, m := range matches {
				if len(m) > 4 {
					nome := normalizzaNomeCaratteristica(m[1])
					valore, _ := strconv.Atoi(m[2])
					mod := (valore - 10) / 2
					// Evita duplicati
					found := false
					for _, e := range existing {
						if e["caratteristica"] == nome {
							found = true
							break
						}
					}
					if !found {
						existing = append(existing, map[string]interface{}{
							"caratteristica": nome,
							"valore":         valore,
							"modificatore":   mod,
						})
					}
				}
			}
			result["caratteristiche"] = existing
		}

		// Sensi
		if m := reSensi.FindStringSubmatch(line); len(m) > 1 && result["_sensi_raw"] == nil {
			result["_sensi_raw"] = strings.TrimSpace(m[1])
		}

		// Lingue
		if m := reLingue.FindStringSubmatch(line); len(m) > 1 && result["_lingue_raw"] == nil {
			result["_lingue_raw"] = strings.TrimSpace(m[1])
		}

		// Abilità
		if m := reAbilita.FindStringSubmatch(line); len(m) > 1 && result["_abilita_raw"] == nil {
			result["_abilita_raw"] = strings.TrimSpace(m[1])
		}
	}

	// Default bonus competenza se GS presente
	if result["grado-sfida"] != nil && result["bonus-competenza"] == nil {
		gs, _ := toInt(result["grado-sfida"])
		result["bonus-competenza"] = gsToBonusCompetenza(gs)
	}

	// Array vuoti di default
	for _, field := range []string{
		"abilità", "resistenze", "immunità", "vulnerabilità",
		"sensi", "linguaggi", "tratti", "attacchi", "azioni", "risorse",
	} {
		if _, ok := result[field]; !ok {
			result[field] = []interface{}{}
		}
	}

	return result
}

// ============================================================================
// ParseIncantesimoHeader — estrae dati strutturati dall'header italiano
// ============================================================================

func ParseIncantesimoHeader(testo string) map[string]interface{} {
	result := map[string]interface{}{
		"documentazione-di-riferimento": "DND 2024",
		"concentrazione":                false,
		"rituale":                       false,
		"sempre-preparato":              false,
	}

	lines := strings.Split(testo, "\n")

	for i, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// "Scuola di Nº livello (classi)"
		if m := reIncantesimoScuolaLivello.FindStringSubmatch(line); len(m) > 2 {
			result["scuola-di-magia"] = normalizzaScuola(m[1])
			if livello, err := strconv.Atoi(m[2]); err == nil {
				result["livello"] = livello
			}
			// Estrai classi dalla parentesi: "(mago, stregone)"
			if idx := strings.Index(line, "("); idx != -1 {
				classiStr := strings.TrimSuffix(line[idx+1:], ")")
				result["classi"] = parseClassi(classiStr)
			}
			// Il nome è la riga precedente non vuota
			for j := i - 1; j >= 0; j-- {
				nome := strings.TrimSpace(lines[j])
				if nome != "" {
					result["nome"] = nome
					break
				}
			}
			continue
		}

		// "Trucchetto di Scuola (classi)"
		if m := reIncantesimoTrucchetto.FindStringSubmatch(line); len(m) > 1 {
			result["livello"] = 0
			result["scuola-di-magia"] = normalizzaScuola(m[1])
			result["sempre-preparato"] = true
			if idx := strings.Index(line, "("); idx != -1 {
				classiStr := strings.TrimSuffix(line[idx+1:], ")")
				result["classi"] = parseClassi(classiStr)
			}
			for j := i - 1; j >= 0; j-- {
				nome := strings.TrimSpace(lines[j])
				if nome != "" {
					result["nome"] = nome
					break
				}
			}
			continue
		}

		// "Tempo di lancio: azione"
		if m := reTempoLancio.FindStringSubmatch(line); len(m) > 1 {
			// Prendi solo la prima parte (prima di eventuale testo doppia colonna)
			val := strings.TrimSpace(m[1])
			val = pulisciDoppiaColonna(val)
			result["tempo-di-lancio"] = val
			continue
		}

		// "Gittata: 45 metri"
		if m := reGittata.FindStringSubmatch(line); len(m) > 1 {
			gittataStr := pulisciDoppiaColonna(strings.TrimSpace(m[1]))
			result["gittata"] = normalizzaGittata(gittataStr)
			continue
		}

		// "Componenti: V, S, M (testo)"
		if m := reComponenti.FindStringSubmatch(line); len(m) > 1 {
			compStr := pulisciDoppiaColonna(strings.TrimSpace(m[1]))
			comps, materiali := parseComponenti(compStr)
			result["componenti"] = comps
			if materiali != "" {
				result["componenti-materiali"] = materiali
			}
			continue
		}

		// "Durata: istantanea"
		if m := reDurata.FindStringSubmatch(line); len(m) > 1 {
			durStr := pulisciDoppiaColonna(strings.TrimSpace(m[1]))
			result["durata"] = durStr
			if strings.Contains(strings.ToLower(durStr), "concentrazione") {
				result["concentrazione"] = true
			}
			continue
		}
	}

	// Default per campi obbligatori
	if result["classi"] == nil {
		result["classi"] = []interface{}{}
	}
	if result["componenti"] == nil {
		result["componenti"] = []string{}
	}

	return result
}

// ============================================================================
// HELPERS
// ============================================================================

// pulisciDoppiaColonna rimuove testo spurio della seconda colonna
// Il PDF a doppia colonna mescola le righe — prendiamo solo la prima parte
// fino a un secondo "Tempo di lancio:", "Gittata:", ecc.
func pulisciDoppiaColonna(s string) string {
	// Se la stringa contiene pattern di un altro incantesimo, tronca
	campiHeader := []string{
		"Tempo di lancio:", "Gittata:", "Componenti:", "Durata:",
		"livello (", "Trucchetto di",
	}
	for _, campo := range campiHeader {
		if idx := strings.Index(s, campo); idx > 0 {
			s = strings.TrimSpace(s[:idx])
		}
	}
	return s
}

func normalizzaTipoCreatura(s string) string {
	m := map[string]string{
		"aberrazione": "Aberrazione", "bestia": "Bestia",
		"celestiale": "Celestiale", "costrutto": "Costrutto",
		"drago": "Drago", "elementale": "Elementale",
		"folletto": "Folletto", "gigante": "Gigante",
		"umanoide": "Umanoide",
		"mostruosità": "Mostruosità", "mostruosita": "Mostruosità",
		"demone": "Demone", "diavolo": "Diavolo",
		"pianta": "Pianta",
		"non morto": "Non Morto", "non-morto": "Non Morto",
		"melma": "Melma",
	}
	key := strings.ToLower(strings.TrimSpace(s))
	if v, ok := m[key]; ok {
		return v
	}
	return s
}

func normalizzaTaglia(s string) string {
	m := map[string]string{
		"minuscolo": "Minuscola", "minuscola": "Minuscola",
		"piccolo": "Piccola", "piccola": "Piccola",
		"medio": "Media", "media": "Media",
		"grande": "Grande",
		"enorme": "Enorme",
		"gargantuesco": "Gargantuesca", "gargantuesca": "Gargantuesca",
	}
	key := strings.ToLower(strings.TrimSpace(s))
	if v, ok := m[key]; ok {
		return v
	}
	return s
}

func normalizzaScuola(s string) string {
	m := map[string]string{
		"trasmutazione": "Transmutazione", "transmutazione": "Transmutazione",
		"necromanzia": "Necromamzia", "necromamzia": "Necromamzia",
	}
	key := strings.ToLower(strings.TrimSpace(s))
	if v, ok := m[key]; ok {
		return v
	}
	// Prima lettera maiuscola, resto invariato
	if len(s) > 0 {
		return strings.ToUpper(s[:1]) + s[1:]
	}
	return s
}

func normalizzaNomeCaratteristica(abbr string) string {
	m := map[string]string{
		"for": "Forza", "des": "Destrezza", "cos": "Costituzione",
		"int": "Intelligenza", "sag": "Saggezza", "car": "Carisma",
	}
	if v, ok := m[strings.ToLower(abbr)]; ok {
		return v
	}
	return abbr
}

func normalizzaGittata(s string) map[string]interface{} {
	lower := strings.ToLower(strings.TrimSpace(s))

	// Sé stessi / incantatore
	if reGittaraSelf.MatchString(lower) {
		return map[string]interface{}{"distanza": "Sé Stessi"}
	}
	// Contatto
	if reGittaraContatto.MatchString(lower) {
		return map[string]interface{}{"distanza": "Tocco"}
	}
	// N metri
	if m := reGittataMetri.FindStringSubmatch(s); len(m) > 1 {
		if val, err := strconv.Atoi(m[1]); err == nil {
			return map[string]interface{}{
				"distanza-minima":  0,
				"distanza-massima": val,
				"unità-di-misura":  "m",
			}
		}
	}
	return map[string]interface{}{"distanza": s}
}

func parseComponenti(s string) ([]string, string) {
	comps := []string{}
	materiali := ""

	parts := strings.SplitN(s, "(", 2)
	if len(parts) > 1 {
		materiali = strings.TrimSuffix(strings.TrimSpace(parts[1]), ")")
	}

	for _, c := range strings.Split(parts[0], ",") {
		c = strings.TrimSpace(c)
		if c == "V" || c == "S" || c == "M" {
			comps = append(comps, c)
		}
	}

	return comps, materiali
}

func parseClassi(s string) []string {
	classi := []string{}
	for _, c := range strings.Split(s, ",") {
		c = strings.ToLower(strings.TrimSpace(c))
		if c != "" {
			classi = append(classi, c)
		}
	}
	return classi
}

// isSezioneHeader verifica se una stringa è un titolo di sezione
// (non un nome di mostro)
func isSezioneHeader(s string) bool {
	sezioniNote := []string{
		"Bruti", "Draghi", "Non Morti", "Demoni", "Diavoli",
		"Giganti", "Goblinoidi", "Elementali", "Costrutti",
		"Bestie", "Umanoidi", "Folletti",
	}
	for _, sec := range sezioniNote {
		if strings.EqualFold(s, sec) {
			return true
		}
	}
	return false
}

func parseGS(gs string) int {
	if strings.Contains(gs, "/") {
		return 0
	}
	v, _ := strconv.Atoi(strings.TrimSpace(gs))
	return v
}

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

func toInt(v interface{}) (int, bool) {
	switch val := v.(type) {
	case int:
		return val, true
	case float64:
		return int(val), true
	case float32:
		return int(val), true
	case int64:
		return int(val), true
	}
	return 0, false
}

func feetToMeters(feet float64) int {
	meters := feet * 0.3048
	rounded := float64(int(meters/1.5+0.5)) * 1.5
	return int(rounded)
}