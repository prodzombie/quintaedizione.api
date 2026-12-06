package deck

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"quintaedizione.api/internal/incantesimi"
	"quintaedizione.api/internal/pdf"
)

// Carte degli incantesimi: formato da gioco (63 × 88 mm), 9 per pagina A4 con
// i segni di taglio, una carta per incantesimo.
//
// Il testo deve entrare in una carta sola. Si prova in quest'ordine:
//  1. descrizione ed effetti avanzati per intero, riducendo il carattere da
//     corpoMassimo a corpoMinimo;
//  2. la sintesi dell'incantesimo (scritta a mano), dichiarata sulla carta;
//  3. il testo abbreviato alla frase che ancora entra, dichiarato sulla carta
//     e segnalato a chi chiama: succede solo a un incantesimo senza sintesi.

const (
	cartaLarghezza = 63.0
	cartaAltezza   = 88.0
	cartePerRiga   = 3
	cartePerPagina = 9
	paginaL        = 210.0
	paginaA        = 297.0
	margineCarta   = 3.0
	piedeAltezza   = 3.2

	corpoMassimo = 8.0
	corpoMinimo  = 6.0
	corpoPasso   = 0.25

	// punti tipografici → millimetri
	puntoMM = 25.4 / 72.0
)

// Carta è ciò che serve per disegnare la carta di un incantesimo.
type Carta struct {
	ID              string
	Nome            string
	Livello         int
	Scuola          string
	Rituale         bool
	TempoDiLancio   string
	Gittata         string
	Componenti      string
	Durata          string
	Descrizione     string
	EffettiAvanzati string
	Sintesi         string
	// Classi: i nomi delle classi che hanno l'incantesimo
	Classi []string
	Fonte  string
}

// Modo in cui il testo di una carta è stato reso.
const (
	TestoIntero     = "intero"
	TestoSintesi    = "sintesi"
	TestoAbbreviato = "abbreviato"
)

// EsitoCarta dice com'è finito il testo di una carta.
type EsitoCarta struct {
	ID    string
	Modo  string
	Corpo float64 // dimensione del carattere del testo, in punti
}

// CartaDa prepara la carta di un incantesimo; nomiClassi traduce gli id
// delle classi nei loro nomi (un id sconosciuto resta com'è).
func CartaDa(inc incantesimi.Incantesimo, nomiClassi map[string]string) Carta {
	c := Carta{
		ID: inc.ID, Nome: inc.Nome, Livello: inc.Livello, Scuola: inc.ScuolaDiMagia, Rituale: inc.Rituale,
		TempoDiLancio: maiuscola(inc.TempoDiLancio),
		Gittata:       gittata(inc),
		Durata:        maiuscola(inc.Durata),
		Descrizione:   strings.TrimSpace(inc.Descrizione),
		Fonte:         inc.DocumentazioneRiferimento,
	}
	c.Componenti = strings.Join(inc.Componenti, ", ")
	if inc.ComponentiMateriali != nil && strings.TrimSpace(*inc.ComponentiMateriali) != "" {
		c.Componenti += " (" + strings.TrimSpace(*inc.ComponentiMateriali) + ")"
	}
	if c.Componenti == "" {
		c.Componenti = "—"
	}
	if inc.EffettiAvanzati != nil {
		c.EffettiAvanzati = strings.TrimSpace(*inc.EffettiAvanzati)
	}
	if inc.Sintesi != nil {
		c.Sintesi = strings.TrimSpace(*inc.Sintesi)
	}
	for _, id := range inc.Classi {
		if nome, ok := nomiClassi[id]; ok {
			c.Classi = append(c.Classi, nome)
		} else {
			c.Classi = append(c.Classi, id)
		}
	}
	return c
}

func maiuscola(s string) string {
	s = strings.TrimSpace(s)
	r, n := utf8.DecodeRuneInString(s)
	if n == 0 {
		return s
	}
	return string(unicode.ToUpper(r)) + s[n:]
}

func numero(v float64) string {
	return strings.Replace(strconv.FormatFloat(v, 'f', -1, 64), ".", ",", 1)
}

func gittata(inc incantesimi.Incantesimo) string {
	g := inc.Gittata
	var testo string
	switch {
	case g.Distanza != nil && *g.Distanza != "":
		testo = *g.Distanza
	case g.Descrizione != nil && *g.Descrizione != "":
		testo = maiuscola(*g.Descrizione)
	case g.DistanzaMassima != nil:
		unita := "m"
		if g.UnitaDiMisura != nil && *g.UnitaDiMisura != "" {
			unita = *g.UnitaDiMisura
		}
		testo = numero(*g.DistanzaMassima) + " " + unita
	default:
		testo = "—"
	}
	if inc.Area != nil && inc.Area.Valore > 0 && inc.TipoArea != nil && *inc.TipoArea != "" {
		testo += fmt.Sprintf(" (%s di %s %s)", *inc.TipoArea, numero(inc.Area.Valore), inc.Area.UnitaDiMisura)
	}
	return testo
}

func (c Carta) sottotitolo() string {
	var s string
	if c.Livello == 0 {
		s = "Trucchetto di " + c.Scuola
	} else {
		s = fmt.Sprintf("%s di %dº livello", c.Scuola, c.Livello)
	}
	if c.Rituale {
		s += " (rituale)"
	}
	return s
}

// etichettaAvanzati è la voce dell'SRD sotto cui stanno gli effetti avanzati.
func (c Carta) etichettaAvanzati() string {
	if c.Livello == 0 {
		return "Potenziamento del trucchetto."
	}
	return "Slot di livello superiore."
}

// caratteri che i caratteri standard del PDF (codifica cp1252) non hanno,
// con ciò che li sostituisce
var sostituzioni = strings.NewReplacer(
	"−", "-", "‑", "-", "‐", "-", "→", "->", "≤", "<=", "≥", ">=", "′", "'", "″", "\"",
	" ", " ", " ", " ", " ", " ", "​", "", "ﬁ", "fi", "ﬂ", "fl",
)

// caratteri di cp1252 fuori da Latin-1
const extraCP1252 = "€‚ƒ„…†‡ˆ‰Š‹ŒŽ‘’“”•–—˜™š›œžŸ"

// NonStampabili restituisce i caratteri del testo che le carte non sanno
// scrivere (dopo le sostituzioni): servono al controllo sul catalogo.
func NonStampabili(s string) []rune {
	var out []rune
	for _, r := range sostituzioni.Replace(s) {
		if r < 0x80 || (r >= 0xa0 && r <= 0xff) || strings.ContainsRune(extraCP1252, r) {
			continue
		}
		out = append(out, r)
	}
	return out
}

// disegnatore disegna le carte su un documento.
type disegnatore struct {
	doc *pdf.Pagine
}

func nuovoDisegnatore() *disegnatore {
	doc := pdf.NuovePagine(0)
	doc.SetAutoPageBreak(false, 0)
	doc.SetCellMargin(0)
	return &disegnatore{doc: doc}
}

func (d *disegnatore) testo(s string) string {
	return d.doc.Testo(sostituzioni.Replace(s))
}

// adatta sceglie la dimensione più grande, tra massima e minima, con cui s
// sta in larghezza; se non ci sta nemmeno alla minima, accorcia s.
func (d *disegnatore) adatta(s, stile string, massima, minima, larghezza float64) (string, float64) {
	for corpo := massima; corpo >= minima-1e-9; corpo -= 0.25 {
		d.doc.SetFont("Helvetica", stile, corpo)
		if d.doc.GetStringWidth(s) <= larghezza {
			return s, corpo
		}
	}
	d.doc.SetFont("Helvetica", stile, minima)
	rune := []rune(s)
	for len(rune) > 1 && d.doc.GetStringWidth(string(rune)+"...") > larghezza {
		rune = rune[:len(rune)-1]
	}
	return string(rune) + "...", minima
}

// corpoCarta è il testo di una carta: un paragrafo principale e, facoltativo,
// un secondo paragrafo introdotto da un'etichetta in grassetto.
type corpoCarta struct {
	principale string
	etichetta  string
	secondo    string
}

// disegna disegna la carta con l'angolo in alto a sinistra in (x, y) e
// restituisce la coordinata y a cui finisce il testo.
func (d *disegnatore) disegna(c Carta, x, y float64, corpo corpoCarta, dimensione float64, nota string) float64 {
	doc := d.doc
	sx, larg := x+margineCarta, cartaLarghezza-2*margineCarta
	doc.SetLeftMargin(sx)
	doc.SetRightMargin(paginaL - (sx + larg))
	doc.SetTextColor(0, 0, 0)

	// nome e sottotitolo
	nome, corpoNome := d.adatta(d.testo(c.Nome), "B", 10, 7, larg)
	doc.SetFont("Helvetica", "B", corpoNome)
	doc.SetXY(sx, y+margineCarta)
	doc.CellFormat(larg, 4.4, nome, "", 2, "L", false, 0, "")
	sotto, corpoSotto := d.adatta(d.testo(c.sottotitolo()), "I", 6.4, 5.5, larg)
	doc.SetFont("Helvetica", "I", corpoSotto)
	doc.CellFormat(larg, 3, sotto, "", 2, "L", false, 0, "")
	d.riga(sx, doc.GetY()+0.5, larg)
	doc.SetY(doc.GetY() + 1.1)

	// le quattro voci
	const altezzaVoce = 2.55
	for _, voce := range [][2]string{
		{"Tempo di lancio", c.TempoDiLancio}, {"Gittata", c.Gittata}, {"Componenti", c.Componenti}, {"Durata", c.Durata},
	} {
		doc.SetX(sx)
		doc.SetFont("Helvetica", "B", 6.2)
		doc.Write(altezzaVoce, d.testo(voce[0]+": "))
		doc.SetFont("Helvetica", "", 6.2)
		doc.Write(altezzaVoce, d.testo(voce[1]))
		doc.Ln(altezzaVoce + 0.15)
	}
	d.riga(sx, doc.GetY()+0.4, larg)
	doc.SetY(doc.GetY() + 1.2)

	// testo
	interlinea := dimensione * puntoMM * 1.13
	doc.SetFont("Helvetica", "", dimensione)
	doc.SetX(sx)
	doc.MultiCell(larg, interlinea, d.testo(corpo.principale), "", "L", false)
	if corpo.secondo != "" {
		doc.SetY(doc.GetY() + interlinea*0.35)
		doc.SetX(sx)
		doc.SetFont("Helvetica", "B", dimensione)
		doc.Write(interlinea, d.testo(corpo.etichetta+" "))
		doc.SetFont("Helvetica", "", dimensione)
		doc.Write(interlinea, d.testo(corpo.secondo))
		doc.Ln(interlinea)
	}
	fine := doc.GetY()

	// piede: classi a sinistra, fonte (e nota sul testo) a destra
	yPiede := y + cartaAltezza - margineCarta - 2
	doc.SetTextColor(90, 90, 90)
	destra := c.Fonte
	if nota != "" {
		destra = nota + " · " + destra
	}
	destra, corpoDestra := d.adatta(d.testo(destra), "", 5, 4.5, larg*0.5)
	doc.SetFont("Helvetica", "", corpoDestra)
	largDestra := doc.GetStringWidth(destra)
	doc.SetXY(sx+larg-largDestra, yPiede)
	doc.CellFormat(largDestra, 2, destra, "", 0, "R", false, 0, "")
	if len(c.Classi) > 0 {
		classi, corpoClassi := d.adatta(d.testo(strings.Join(c.Classi, ", ")), "", 5, 4, larg-largDestra-1.5)
		doc.SetFont("Helvetica", "", corpoClassi)
		doc.SetXY(sx, yPiede)
		doc.CellFormat(larg-largDestra-1.5, 2, classi, "", 0, "L", false, 0, "")
	}
	doc.SetTextColor(0, 0, 0)
	return fine
}

func (d *disegnatore) riga(x, y, larghezza float64) {
	d.doc.SetDrawColor(120, 120, 120)
	d.doc.SetLineWidth(0.15)
	d.doc.Line(x, y, x+larghezza, y)
}

// limiteTesto è la coordinata y oltre la quale il testo invade il piede.
func limiteTesto(y float64) float64 {
	return y + cartaAltezza - margineCarta - piedeAltezza
}

// entra dice se il corpo, a quella dimensione, sta nella carta: la disegna
// su un documento di prova e guarda dove finisce il testo.
func entra(c Carta, corpo corpoCarta, dimensione float64) bool {
	prova := nuovoDisegnatore()
	prova.doc.AddPage()
	return prova.disegna(c, 0, 0, corpo, dimensione, "") <= limiteTesto(0)+1e-6
}

// dimensionePer restituisce la dimensione più grande con cui il corpo entra.
func dimensionePer(c Carta, corpo corpoCarta) (float64, bool) {
	for dimensione := corpoMassimo; dimensione >= corpoMinimo-1e-9; dimensione -= corpoPasso {
		if entra(c, corpo, dimensione) {
			return dimensione, true
		}
	}
	return 0, false
}

// frasi divide un testo dopo i punti fermi.
func frasi(s string) []string {
	var out []string
	inizio := 0
	for i := 0; i < len(s)-1; i++ {
		if (s[i] == '.' || s[i] == '!' || s[i] == '?') && s[i+1] == ' ' {
			out = append(out, s[inizio:i+1])
			inizio = i + 2
		}
	}
	if inizio < len(s) {
		out = append(out, s[inizio:])
	}
	return out
}

// componi sceglie testo e dimensione della carta.
func componi(c Carta) (corpoCarta, float64, string) {
	intero := corpoCarta{principale: c.Descrizione}
	if c.EffettiAvanzati != "" {
		intero.etichetta, intero.secondo = c.etichettaAvanzati(), c.EffettiAvanzati
	}
	if dimensione, ok := dimensionePer(c, intero); ok {
		return intero, dimensione, TestoIntero
	}
	if c.Sintesi != "" {
		sintesi := corpoCarta{principale: c.Sintesi}
		if dimensione, ok := dimensionePer(c, sintesi); ok {
			return sintesi, dimensione, TestoSintesi
		}
	}
	// ultima risorsa: le frasi che entrano alla dimensione minima
	base := c.Descrizione
	if c.Sintesi != "" {
		base = c.Sintesi
	}
	parti := frasi(base)
	for n := len(parti) - 1; n >= 1; n-- {
		abbreviato := corpoCarta{principale: strings.Join(parti[:n], " ") + " [...]"}
		if entra(c, abbreviato, corpoMinimo) {
			return abbreviato, corpoMinimo, TestoAbbreviato
		}
	}
	return corpoCarta{principale: "[...]"}, corpoMinimo, TestoAbbreviato
}

// GeneraCarte disegna le carte nell'ordine dato e restituisce il PDF e, per
// ogni carta, com'è stato reso il testo.
func GeneraCarte(carte []Carta) ([]byte, []EsitoCarta, error) {
	if len(carte) == 0 {
		return nil, nil, fmt.Errorf("nessuna carta da disegnare")
	}
	d := nuovoDisegnatore()
	d.doc.SetTitle(d.testo("Carte degli incantesimi"), false)
	x0 := (paginaL - cartePerRiga*cartaLarghezza) / 2
	y0 := (paginaA - (cartePerPagina/cartePerRiga)*cartaAltezza) / 2
	esiti := make([]EsitoCarta, 0, len(carte))
	for i, c := range carte {
		posizione := i % cartePerPagina
		if posizione == 0 {
			d.doc.AddPage()
			d.segniDiTaglio(x0, y0)
		}
		x := x0 + float64(posizione%cartePerRiga)*cartaLarghezza
		y := y0 + float64(posizione/cartePerRiga)*cartaAltezza
		corpo, dimensione, modo := componi(c)
		nota := ""
		switch modo {
		case TestoSintesi:
			nota = "Sintesi"
		case TestoAbbreviato:
			nota = "Testo abbreviato"
		}
		// bordo leggero: guida per il taglio
		d.doc.SetDrawColor(200, 200, 200)
		d.doc.SetLineWidth(0.1)
		d.doc.Rect(x, y, cartaLarghezza, cartaAltezza, "D")
		d.disegna(c, x, y, corpo, dimensione, nota)
		esiti = append(esiti, EsitoCarta{ID: c.ID, Modo: modo, Corpo: dimensione})
	}
	dati, err := d.doc.Bytes()
	if err != nil {
		return nil, nil, err
	}
	return dati, esiti, nil
}

// segniDiTaglio disegna, nei margini della pagina, i segni in corrispondenza
// dei bordi delle carte.
func (d *disegnatore) segniDiTaglio(x0, y0 float64) {
	const lungo, stacco = 4.0, 1.5
	righe := cartePerPagina / cartePerRiga
	d.doc.SetDrawColor(0, 0, 0)
	d.doc.SetLineWidth(0.2)
	for i := 0; i <= cartePerRiga; i++ {
		x := x0 + float64(i)*cartaLarghezza
		d.doc.Line(x, y0-stacco-lungo, x, y0-stacco)
		yBasso := y0 + float64(righe)*cartaAltezza
		d.doc.Line(x, yBasso+stacco, x, yBasso+stacco+lungo)
	}
	for j := 0; j <= righe; j++ {
		y := y0 + float64(j)*cartaAltezza
		d.doc.Line(x0-stacco-lungo, y, x0-stacco, y)
		xDestra := x0 + cartePerRiga*cartaLarghezza
		d.doc.Line(xDestra+stacco, y, xDestra+stacco+lungo, y)
	}
}
