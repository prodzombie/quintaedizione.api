package personaggi

import (
	"context"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Catalogo legge una voce del catalogo nella forma in cui la restituisce
// l'API (le chiavi sono quelle dello swagger); nil se la voce non esiste.
type Catalogo interface {
	Leggi(ctx context.Context, genere, id string) (map[string]interface{}, error)
}

// Service calcola la scheda di un personaggio.
type Service interface {
	Calcola(ctx context.Context, p Personaggio) (Scheda, error)
}

type service struct{ catalogo Catalogo }

func NewService(catalogo Catalogo) Service { return &service{catalogo: catalogo} }

// ---------------------------------------------------------------------------
// Lettura dei documenti del catalogo
// ---------------------------------------------------------------------------

type doc = map[string]interface{}

func testo(m doc, chiave string) string {
	s, _ := m[chiave].(string)
	return s
}

func numero(m doc, chiave string) (float64, bool) {
	switch v := m[chiave].(type) {
	case float64:
		return v, true
	case int:
		return float64(v), true
	}
	return 0, false
}

func intero(m doc, chiave string) int {
	n, _ := numero(m, chiave)
	return int(n)
}

func vero(m doc, chiave string) bool {
	b, _ := m[chiave].(bool)
	return b
}

func oggetto(m doc, chiave string) doc {
	o, _ := m[chiave].(map[string]interface{})
	return o
}

func elenco(m doc, chiave string) []doc {
	voci, _ := m[chiave].([]interface{})
	out := make([]doc, 0, len(voci))
	for _, v := range voci {
		if o, ok := v.(map[string]interface{}); ok {
			out = append(out, o)
		}
	}
	return out
}

func stringhe(m doc, chiave string) []string {
	voci, _ := m[chiave].([]interface{})
	out := make([]string, 0, len(voci))
	for _, v := range voci {
		if s, ok := v.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

func modificatoreDi(punteggio int) int {
	// arrotondamento verso il basso anche per i punteggi dispari sotto il 10
	return (punteggio - 10 - ((punteggio-10)%2+2)%2) / 2
}

func conSegno(n int) string {
	if n >= 0 {
		return "+" + strconv.Itoa(n)
	}
	return strconv.Itoa(n)
}

func contiene(voci []string, valore string) bool {
	for _, v := range voci {
		if strings.EqualFold(v, valore) {
			return true
		}
	}
	return false
}

func aggiungiUnico(voci []string, valore string) []string {
	if valore == "" || contiene(voci, valore) {
		return voci
	}
	return append(voci, valore)
}

// ---------------------------------------------------------------------------
// Controlli sulle scelte
// ---------------------------------------------------------------------------

var serieStandard = []int{15, 14, 13, 12, 10, 8}

// costoAcquisto: il costo in punti di ogni punteggio, da 8 a 15.
var costoAcquisto = map[int]int{8: 0, 9: 1, 10: 2, 11: 3, 12: 4, 13: 5, 14: 7, 15: 9}

const puntiAcquisto = 27

func validaPunteggi(p Punteggi) error {
	valori := p.Valori()
	switch p.Metodo {
	case MetodoSerieStandard:
		avuti := make([]int, 0, 6)
		for _, c := range Caratteristiche {
			avuti = append(avuti, valori[c])
		}
		sort.Sort(sort.Reverse(sort.IntSlice(avuti)))
		for i, v := range serieStandard {
			if avuti[i] != v {
				return errRichiesta("punteggi: con la serie standard i sei valori sono 15, 14, 13, 12, 10 e 8, uno per caratteristica")
			}
		}
	case MetodoAcquisto:
		spesi := 0
		for _, c := range Caratteristiche {
			costo, ok := costoAcquisto[valori[c]]
			if !ok {
				return errRichiesta("punteggi: con l'acquisto a punti ogni valore sta tra 8 e 15 (%s vale %d)", c, valori[c])
			}
			spesi += costo
		}
		if spesi > puntiAcquisto {
			return errRichiesta("punteggi: l'acquisto a punti costa %d punti, il massimo è %d", spesi, puntiAcquisto)
		}
	case MetodoLibero:
		for _, c := range Caratteristiche {
			if valori[c] < 3 || valori[c] > 18 {
				return errRichiesta("punteggi: ogni valore sta tra 3 e 18 (%s vale %d)", c, valori[c])
			}
		}
	default:
		return errRichiesta("punteggi: il metodo è %q, %q oppure %q", MetodoSerieStandard, MetodoAcquisto, MetodoLibero)
	}
	return nil
}

// validaRuolo: giocatore o png; le note del master solo per un png, con un
// atteggiamento tra quelli delle regole 2024.
func validaRuolo(p Personaggio) error {
	if p.Ruolo != "" && p.Ruolo != RuoloGiocatore && p.Ruolo != RuoloPNG {
		return errRichiesta("ruolo: %q non è un ruolo (giocatore o png)", p.Ruolo)
	}
	if p.NotePNG == nil {
		return nil
	}
	if p.RuoloEffettivo() != RuoloPNG {
		return errRichiesta("note-png: valgono solo per un personaggio con ruolo png")
	}
	if a := p.NotePNG.Atteggiamento; a != "" && a != "amichevole" && a != "indifferente" && a != "ostile" {
		return errRichiesta("note-png.atteggiamento: %q non è un atteggiamento (amichevole, indifferente o ostile)", a)
	}
	return nil
}

func validaAumenti(nome string, aumenti []Aumento) error {
	for _, a := range aumenti {
		if !contiene(Caratteristiche, a.Caratteristica) {
			return errRichiesta("%s: %q non è una caratteristica", nome, a.Caratteristica)
		}
		if a.Valore < 1 || a.Valore > 2 {
			return errRichiesta("%s: ogni aumento vale 1 o 2", nome)
		}
	}
	return nil
}

// ---------------------------------------------------------------------------
// Stato del calcolo
// ---------------------------------------------------------------------------

type calcolo struct {
	p      Personaggio
	scheda Scheda
	bonus  int // bonus di competenza

	punteggi                map[string]int
	competenzaTS            map[string]bool
	bonusTS                 map[string]int
	bonusTuttiTS            int
	abilita                 map[string]int // 0 nessuna, 1 competenza, 2 maestria
	bonusAbilita            map[string]int
	velocita                map[string]float64
	unitaVelocita           string
	caBonus                 int
	caBasi                  []caBase
	pfFissi                 int
	pfPerLivello            int
	iniziativa              int
	bonusColpire            map[string]int // "Tutti", "Melee", "Distanza", "Arma"
	attacchiPerAzione       int
	strumenti               []string
	competenzeExtraArmature []string
	// multiclasse
	armiDaGuerra  bool             // competenza data da una classe presa dopo la prima
	// armiDaGuerraDa: il privilegio o l'opzione che dà la competenza nelle armi da guerra
	armiDaGuerraDa string
	// armiExtra: competenze in singole armi (id, in minuscolo) o nelle armi
	// semplici («categoria:semplice») date da tratti e scelte; armiExtraNomi
	// come si scrivono tra le competenze della scheda
	armiExtra     map[string]bool
	armiExtraNomi []string
	attacchiExtra map[string]int   // classe -> attacchi per azione che il suo privilegio dà
	nomiPrivilegi map[string][]int // nome di un privilegio di classe -> posizioni in scheda.Privilegi
	// scelte dei tratti: le risposte del personaggio per id, quelle a cui
	// una scelta ha corrisposto, i talenti indicati come risposta
	risposte        map[string][]string
	risposteUsate   map[string]bool
	talentiDaScelte []talentoScelto
	// fonteCorrente: da dove viene il modificatore che si sta applicando
	fonteCorrente fonte
	// incantesimi dati dai tratti e caratteristica da incantatore scelta per
	// famiglia di fonte (vedi incantesimi_tratti.go)
	incTratti      []incantesimoTratto
	incOggetti     []incantesimoOggetto // gli incantesimi degli oggetti magici in uso (attacchi_incantesimi.go)
	carIncantatore map[string]string
	// danniExtra: i dadi di danno in più degli attacchi (Colpi radiosi del
	// paladino: 1d8 radiosi con le armi da mischia e senz'armi), per ambito
	danniExtra []dannoExtra
	// classePatto: la classe con la Magia del patto (warlock), i cui
	// incantesimi si lanciano al livello degli slot del patto
	classePatto string
	// trattiAzioni: i tratti con attacchi, cure o azioni, calcolati alla fine
	// quando punteggi e bonus sono definitivi (tratti_azioni.go)
	trattiAzioni []trattoConAzioni
	// effetti_estesi.go: soglia di critico per ambito (tiri propri), modifiche
	// agli incantesimi, nomi degli effetti e ciò che attivano
	critico        map[string]int
	modIncantesimi []modificaIncantesimo
	nomiEffetti    map[string]bool
	attivazioni    []attivazione
}

// dannoExtra: «1d8 Radioso» per gli attacchi di un ambito (Tutti, Arma,
// Melee, Distanza, Colpo senz'armi), eventualmente solo con una caratteristica.
type dannoExtra struct {
	testo, ambito, caratteristica string
}

// testoDannoExtra: «1d8 Radioso», «2d6 Fuoco», «1d4 +1»; vuoto se la formula
// non ha dadi (i valori fissi si sommano al danno dell'arma).
func (c *calcolo) testoDannoExtra(m doc) string {
	f := oggetto(m, "valore")
	n, dado := intero(f, "numero-di-dadi"), testo(f, "tipo-di-dado")
	if n <= 0 || dado == "" {
		return ""
	}
	t := fmt.Sprintf("%d%s", n, dado)
	fisso := intero(f, "valore-fisso")
	if vero(f, "bonus-competenza") {
		fisso += c.bonus
	}
	if fisso != 0 {
		t += " " + conSegno(fisso)
	}
	tipi := []string{}
	lista, _ := m["tipo-di-danno"].([]interface{})
	for _, x := range lista {
		if s, ok := x.(string); ok {
			tipi = append(tipi, s)
		} else if d, ok := x.(map[string]interface{}); ok && testo(d, "tipo-di-danno") != "" {
			tipi = append(tipi, testo(d, "tipo-di-danno"))
		}
	}
	return strings.TrimSpace(t + " " + strings.Join(tipi, " o "))
}

// danniExtraPer: i danni in più di un attacco con quell'ambito e quella
// caratteristica (es. un'arma da mischia: Tutti, Arma, Melee).
func (c *calcolo) danniExtraPer(car string, ambiti ...string) []string {
	var out []string
	for _, d := range c.danniExtra {
		if d.caratteristica != "" && d.caratteristica != car {
			continue
		}
		if d.ambito == "Tutti" || contiene(ambiti, d.ambito) {
			out = append(out, d.testo)
		}
	}
	return out
}

type caBase struct {
	valore          int
	caratteristiche []string
	consenteScudo   bool
	// ancheConArmatura: vale anche con un'armatura indossata, se dà di più
	// (un'armatura naturale: «questa è la tua CA se l'armatura ti dà meno»)
	ancheConArmatura bool
	fonte            string
}

// fonte è l'origine di un gruppo di tratti.
type fonte struct {
	tipo, id, nome string
	livello        int
	// classe e idClasse: per i privilegi di classe e sottoclasse, la classe
	classe, idClasse string
}

func (f fonte) origine() Origine {
	return Origine{Tipo: f.tipo, ID: f.id, Nome: f.nome, Livello: f.livello, IDClasse: f.idClasse, Classe: f.classe}
}

// voce aggiunge una difesa, un senso o una lingua, se non c'è già: vale la
// prima origine che la dà.
func voce(voci []VoceScheda, descrizione string, f fonte) []VoceScheda {
	descrizione = strings.TrimSpace(descrizione)
	if descrizione == "" {
		return voci
	}
	for _, v := range voci {
		if strings.EqualFold(v.Descrizione, descrizione) {
			return voci
		}
	}
	return append(voci, VoceScheda{Descrizione: descrizione, Origine: f.origine()})
}

func nuovoCalcolo(p Personaggio) *calcolo {
	c := &calcolo{p: p, punteggi: p.Punteggi.Valori(), competenzaTS: map[string]bool{}, bonusTS: map[string]int{},
		abilita: map[string]int{}, bonusAbilita: map[string]int{}, velocita: map[string]float64{}, unitaVelocita: "m",
		bonusColpire: map[string]int{}, attacchiPerAzione: 1, attacchiExtra: map[string]int{}, nomiPrivilegi: map[string][]int{},
		carIncantatore: map[string]string{}}
	c.scheda = Scheda{Nome: p.Nome, Ruolo: p.RuoloEffettivo(), Livello: p.LivelloTotale(), Classi: []ClasseScheda{}, Attacchi: []AttaccoScheda{}, Risorse: []RisorsaScheda{}, Valori: []ValoreScheda{},
		Privilegi: []PrivilegioScheda{}, TalentiSpettanti: []TalentoSpettante{}, Scelte: []SceltaScheda{}, Difese: []VoceScheda{}, Sensi: []VoceScheda{}, Lingue: []VoceScheda{},
		Equipaggiamento: []OggettoScheda{}, AltriEffetti: []EffettoScheda{}, Avvisi: []string{},
		Competenze: CompetenzeScheda{Armature: []string{}, Strumenti: []string{}}}
	c.risposte, c.risposteUsate = map[string][]string{}, map[string]bool{}
	for _, r := range p.Scelte {
		c.risposte[r.IDScelta] = r.Valori
	}
	return c
}

func (c *calcolo) avviso(formato string, args ...interface{}) {
	c.scheda.Avvisi = aggiungiUnico(c.scheda.Avvisi, fmt.Sprintf(formato, args...))
}

func (c *calcolo) soloLetto(f fonte, descrizione string) {
	c.scheda.Copertura.ModificatoriSoloLetti++
	if descrizione == "" {
		return
	}
	// un effetto con più modificatori (es. vantaggio ai tiri salvezza su
	// Intelligenza, Saggezza e Carisma) dà una riga sola: la descrizione è
	// quella dell'effetto
	o := f.origine()
	for _, e := range c.scheda.AltriEffetti {
		if e.Descrizione == descrizione && e.Origine == o {
			return
		}
	}
	c.scheda.AltriEffetti = append(c.scheda.AltriEffetti, EffettoScheda{Origine: o, Descrizione: descrizione})
}

func (c *calcolo) mod(caratteristica string) int { return modificatoreDi(c.punteggi[caratteristica]) }

// massimoDaFormula calcola il massimo di una risorsa dalla sua formula
// (schema Formula): valore fisso con le scalature per livello, modificatore di
// una caratteristica, bonus di competenza, moltiplicatore del livello; poi il
// minimo. Il livello è quello della classe della fonte se la formula lo dice
// (livello-riferimento "classe"), altrimenti quello del personaggio. false se
// la formula non ha niente di calcolabile (solo una descrizione).
func (c *calcolo) massimoDaFormula(fm doc, f fonte) (int, bool) {
	livello := c.p.LivelloTotale()
	if testo(fm, "livello-riferimento") == "classe" && f.idClasse != "" {
		for _, cl := range c.p.Classi {
			if cl.IDClasse == f.idClasse {
				livello = cl.Livello
			}
		}
	}
	totale, calcolabile := 0, false
	if _, ok := numero(fm, "valore-fisso"); ok {
		totale, calcolabile = intero(fm, "valore-fisso"), true
	}
	for _, s := range elenco(fm, "scalatura") {
		if livello >= intero(s, "livello") {
			if _, ok := numero(s, "valore-fisso"); ok {
				totale, calcolabile = intero(s, "valore-fisso"), true
			}
		}
	}
	if car := testo(fm, "caratteristica"); car != "" {
		totale, calcolabile = totale+c.mod(car), true
	}
	if vero(fm, "bonus-competenza") {
		totale, calcolabile = totale+c.bonus, true
	}
	if _, ok := numero(fm, "moltiplicatore-livello"); ok {
		totale, calcolabile = totale+intero(fm, "moltiplicatore-livello")*livello, true
	}
	// una colonna intera della tabella della classe (es. "Danni dell'Ira");
	// una colonna a dado è dei dadi della formula (testoFormula)
	if nome := testo(fm, "valore-di-classe"); nome != "" {
		if n, err := strconv.Atoi(c.valoreScheda(nome)); err == nil {
			totale, calcolabile = totale+n, true
		}
	}
	if !calcolabile {
		return 0, false
	}
	if _, ok := numero(fm, "minimo"); ok && totale < intero(fm, "minimo") {
		totale = intero(fm, "minimo")
	}
	return totale, true
}

// valoreScheda: il valore di una colonna della tabella di classe già in
// scheda (es. "Dado di Arti Marziali" → "1d8"); vuoto se non c'è
func (c *calcolo) valoreScheda(nome string) string {
	for _, v := range c.scheda.Valori {
		if strings.EqualFold(v.Nome, nome) {
			return v.Valore
		}
	}
	return ""
}

// haPrivilegio: il personaggio ha un privilegio con questo nome (da qualsiasi fonte)
func (c *calcolo) haPrivilegio(nome string) bool {
	for _, p := range c.scheda.Privilegi {
		if strings.EqualFold(p.Nome, nome) {
			return true
		}
	}
	return false
}

// valoreFormula legge una Formula fatta di un valore fisso o del bonus di
// competenza; le formule con dadi o caratteristiche non sono un numero.
func (c *calcolo) valoreFormula(f doc) (int, bool) {
	if f == nil {
		return 0, false
	}
	for chiave := range f {
		if chiave != "valore-fisso" && chiave != "bonus-competenza" && chiave != "valore-di-classe" && chiave != "descrizione" {
			return 0, false
		}
	}
	valore := intero(f, "valore-fisso")
	if vero(f, "bonus-competenza") {
		valore += c.bonus
	}
	if nome := testo(f, "valore-di-classe"); nome != "" {
		n, err := strconv.Atoi(c.valoreScheda(nome))
		if err != nil {
			return 0, false
		}
		valore += n
	}
	return valore, true
}

// ---------------------------------------------------------------------------
// Modificatori
// ---------------------------------------------------------------------------

// applica somma un modificatore ai valori della scheda; restituisce false se
// il modificatore è di un tipo che la scheda può solo riportare.
func (c *calcolo) applica(m doc, arma *armaInUso) bool {
	switch testo(m, "tipo-modificatore") {
	case "TipoModBonusCaratteristica":
		car := testo(m, "caratteristica")
		if !contiene(Caratteristiche, car) {
			return false
		}
		massimo := 20
		if n, ok := numero(m, "massimo"); ok {
			massimo = int(n)
		}
		nuovo := c.punteggi[car] + intero(m, "valore")
		if nuovo > massimo {
			nuovo = massimo
		}
		if nuovo > c.punteggi[car] {
			c.punteggi[car] = nuovo
		}
	case "TipoModCompetenzaTiroSalvezza":
		c.competenzaTS[testo(m, "caratteristica")] = true
	case "TipoModCompetenzaAbilita":
		nome := testo(oggetto(m, "abilità"), "abilità")
		if nome == "" {
			return false
		}
		grado := 1
		if testo(m, "competenza") == "Maestria" || vero(oggetto(m, "abilità"), "expertise") {
			grado = 2
		}
		c.competente(nome, grado)
	case "TipoModAbilita":
		nome := testo(oggetto(m, "abilità"), "abilità")
		if nome == "" {
			return false
		}
		c.bonusAbilita[chiaveAbilita(nome)] += intero(m, "valore")
	case "TipoModValoreTiroSalvezza":
		if testo(m, "tipo-modifica") != "somma" {
			return false
		}
		c.bonusTS[testo(m, "caratteristica")] += intero(m, "valore")
	case "TipoModVelocita":
		if testo(m, "tipo-modifica") != "somma" {
			return false
		}
		v, _ := numero(m, "valore")
		c.velocita[testo(m, "tipo")] += v
	case "TipoModClasseArmatura":
		if testo(m, "tipo-modifica") != "somma" {
			return false
		}
		c.caBonus += intero(m, "valore")
	case "TipoModClasseArmaturaBase":
		consente := true
		if b, ok := m["consente-scudo"].(bool); ok {
			consente = b
		}
		c.caBasi = append(c.caBasi, caBase{valore: intero(m, "valore-base"), caratteristiche: stringhe(m, "caratteristiche"), consenteScudo: consente,
			ancheConArmatura: vero(m, "anche-con-armatura")})
	case "TipoModPuntiVitaMassimi":
		if _, ok := numero(m, "per-livello"); ok {
			c.pfPerLivello += intero(m, "per-livello")
		} else {
			c.pfFissi += intero(m, "punti-vita")
		}
	case "TipoModIniziativa":
		// scambio, prima o ultima posizione, vantaggio: non sono un numero
		if t := testo(m, "tipo-modifica"); t != "" && t != "somma" {
			return false
		}
		c.iniziativa += intero(m, "iniziativa")
		if v := oggetto(m, "valore"); v != nil {
			if x, ok := c.massimoDaFormula(v, c.fonteCorrente); ok {
				c.iniziativa += x
			}
		}
	case "TipoModCritico":
		// sui tiri contro il bersaglio non è un valore del personaggio
		if testo(m, "soggetto") == "contro" {
			return false
		}
		minimo := intero(m, "valore-minimo")
		if minimo < 2 || minimo > 19 {
			return false
		}
		ambito := testo(m, "si-applica-a")
		if ambito == "" {
			ambito = "Tutti"
		}
		if c.critico == nil {
			c.critico = map[string]int{}
		}
		if v, ok := c.critico[ambito]; !ok || minimo < v {
			c.critico[ambito] = minimo
		}
	case "TipoModIncantesimo":
		c.modIncantesimi = append(c.modIncantesimi, modificaIncantesimo{m: m, fonte: c.fonteCorrente.nome})
	case "TipoModAttacchiExtra":
		if n := intero(m, "numero-attacchi"); n > c.attacchiPerAzione {
			c.attacchiPerAzione = n
		}
	case "TipoModLingua":
		c.scheda.Lingue = voce(c.scheda.Lingue, testo(oggetto(m, "lingua"), "nome"), c.fonteCorrente)
	case "TipoModSenso":
		senso := oggetto(m, "senso")
		nome := testo(senso, "nome")
		if g := oggetto(senso, "gittata"); g != nil {
			if d, ok := numero(g, "distanza-massima"); ok {
				nome += fmt.Sprintf(" %s %s", strconv.FormatFloat(d, 'f', -1, 64), testo(g, "unità-di-misura"))
			}
		}
		c.scheda.Sensi = voce(c.scheda.Sensi, nome, c.fonteCorrente)
	case "TipoModDifesa":
		difesa := oggetto(m, "difesa")
		cosa := testo(difesa, "tipo-di-danno")
		if cosa == "" {
			cosa = testo(difesa, "tipo-di-condizione")
		}
		if cosa == "Tutti" {
			cosa = "tutti i danni"
		}
		descrizione := testo(m, "tipo") + ": " + cosa
		if eccetto := stringhe(difesa, "eccetto"); len(eccetto) > 0 {
			descrizione += " (eccetto " + strings.Join(eccetto, ", ") + ")"
		}
		c.scheda.Difese = voce(c.scheda.Difese, descrizione, c.fonteCorrente)
	case "TipoModCompetenzaUtensile":
		c.strumenti = aggiungiUnico(c.strumenti, testo(m, "id-utensile"))
	case "TipoModCompetenzaArmatura":
		// una categoria (Leggera, Media, Pesante, Scudo): entra nelle competenze in armatura
		c.competenzeExtraArmature = aggiungiUnico(c.competenzeExtraArmature, testo(m, "id-armatura"))
	case "TipoModCompetenzaArma":
		// le armi da guerra (id-arma «Marziale», es. l'Ordine divino Protettore),
		// le armi semplici («Semplice») o una singola arma (il suo id, es. il
		// tratto di una specie: «competenza con la spada lunga»)
		id := strings.ToLower(strings.TrimSpace(testo(m, "id-arma")))
		switch {
		case id == "":
			return false
		case id == "marziale" || strings.Contains(id, "guerra"):
			if c.armiDaGuerraDa == "" {
				c.armiDaGuerraDa = c.fonteCorrente.nome
			}
		default:
			if c.armiExtra == nil {
				c.armiExtra = map[string]bool{}
			}
			if id == "semplice" || id == "semplici" || strings.Contains(id, "armi semplici") {
				id = "categoria:semplice"
			}
			if !c.armiExtra[id] {
				c.armiExtra[id] = true
				c.armiExtraNomi = append(c.armiExtraNomi, nomeArmaDaID(id)+" ("+c.fonteCorrente.nome+")")
			}
		}
	case "TipoModGlobaleTiroPerColpireArma":
		c.bonusColpire[testo(m, "tipo")] += intero(m, "bonus-tiro-per-colpire")
	case "TipoModTiro":
		valore, ok := c.valoreFormula(oggetto(m, "valore"))
		if !ok {
			return false
		}
		if vero(m, "sottrazione") {
			valore = -valore
		}
		applicato := false
		for _, a := range stringhe(m, "si-applica-a") {
			switch a {
			case "tiro iniziativa":
				c.iniziativa += valore
				applicato = true
			case "tiro salvezza":
				if car := testo(m, "caratteristica"); car == "" || car == "Tutte" {
					c.bonusTuttiTS += valore
				} else {
					c.bonusTS[car] += valore
				}
				applicato = true
			case "tiro per colpire":
				tipo := testo(m, "tipo-attacco")
				if tipo == "Incantesimo" {
					return false
				}
				if arma != nil {
					arma.bonusColpire += valore
				} else {
					if tipo == "" {
						tipo = "Tutti"
					}
					c.bonusColpire[tipo] += valore
				}
				applicato = true
			}
		}
		return applicato
	case "TipoModDanno":
		// il danno aggiuntivo di un'arma magica vale per quell'arma; i dadi in
		// più di un privilegio (Colpi radiosi) valgono per gli attacchi del
		// loro ambito; un valore fisso senza arma dipende da come si attacca
		if extra := c.testoDannoExtra(m); extra != "" {
			if arma != nil {
				arma.danniExtra = append(arma.danniExtra, extra)
				return true
			}
			ambito := testo(m, "si-applica-a")
			if ambito == "" {
				ambito = "Tutti"
			}
			if ambito == "Incantesimo" {
				return false
			}
			c.danniExtra = append(c.danniExtra, dannoExtra{testo: extra, ambito: ambito, caratteristica: testo(m, "caratteristica-attacco")})
			return true
		}
		valore, ok := c.valoreFormula(oggetto(m, "valore"))
		if arma == nil || !ok {
			return false
		}
		arma.bonusDanno += valore
	default:
		return false
	}
	return true
}

func chiaveAbilita(nome string) string { return strings.ToLower(strings.TrimSpace(nome)) }

func (c *calcolo) competente(nome string, grado int) {
	if chiave := chiaveAbilita(nome); c.abilita[chiave] < grado {
		c.abilita[chiave] = grado
	}
}

// descrizioneModificatore dice in breve un modificatore che la scheda non
// calcola.
func descrizioneModificatore(m doc, effetto doc) string {
	if d := strings.TrimSpace(testo(effetto, "descrizione")); d != "" {
		return d
	}
	return strings.TrimPrefix(testo(m, "tipo-modificatore"), "TipoMod")
}

// senzaCondizione: i modificatori la cui condizione è già nel valore che
// modificano (la classe armatura senza armatura vale se non c'è un'armatura,
// gli attacchi extra valgono con l'azione di Attacco).
var senzaCondizione = map[string]bool{"TipoModClasseArmaturaBase": true, "TipoModAttacchiExtra": true}

// applicaEffetti applica i modificatori di un elenco di effetti. Un effetto
// che vale solo a certe condizioni non entra nei valori della scheda, tranne
// i modificatori di senzaCondizione.
func (c *calcolo) applicaEffetti(f fonte, effetti []doc, condizioneTratto string, arma *armaInUso) {
	for _, e := range effetti {
		condizione := condizioneTratto
		if condizione == "" {
			condizione = testo(e, "condizione-applicazione")
		}
		// un effetto con un innesco vale solo quando scatta (effetti_estesi.go)
		if quando := testoInnesco(oggetto(e, "innesco")); quando != "" && condizione == "" {
			condizione = quando
		}
		c.registraAttivazioni(e, f)
		// un effetto per altri (alleati, nemici…) non cambia i valori di chi lo possiede
		bersagli, perAltri := c.suAltri(e, f)
		for _, m := range elenco(e, "modificatori") {
			tipo := testo(m, "tipo-modificatore")
			if perAltri {
				c.soloLetto(f, descrizioneModificatore(m, e)+" ("+bersagli+")")
				continue
			}
			if condizione != "" && !senzaCondizione[tipo] {
				c.soloLetto(f, descrizioneModificatore(m, e)+" ("+condizione+")")
				continue
			}
			// una modifica agli incantesimi che costa una risorsa si sceglie a
			// ogni lancio (es. Metamagia): non cambia la scheda
			if tipo == "TipoModIncantesimo" && oggetto(e, "consumo-risorsa") != nil {
				c.soloLetto(f, descrizioneModificatore(m, e)+" ("+c.costo(e, doc{})+")")
				continue
			}
			prima := len(c.caBasi)
			c.fonteCorrente = f
			if tipo == "TipoModAttacchiExtra" {
				if n := intero(m, "numero-attacchi"); n > c.attacchiExtra[f.classe] {
					c.attacchiExtra[f.classe] = n
				}
			}
			if c.applica(m, arma) {
				c.scheda.Copertura.ModificatoriApplicati++
				if len(c.caBasi) > prima {
					c.caBasi[len(c.caBasi)-1].fonte = f.nome
				}
			} else {
				c.soloLetto(f, descrizioneModificatore(m, e))
			}
		}
	}
}

// trattoStrutturato dice se un tratto ha qualcosa oltre al testo.
func trattoStrutturato(t doc) bool {
	for _, chiave := range []string{"effetti", "risorse", "attacchi", "cure", "scelte", "incantesimi", "azioni", "prove", "ingredienti"} {
		if voci, ok := t[chiave].([]interface{}); ok && len(voci) > 0 {
			return true
		}
	}
	return false
}

func recuperoRisorsa(r doc) string {
	switch {
	case vero(r, "reset-con-riposo-breve"):
		return "riposo breve"
	case vero(r, "reset-con-riposo-lungo"):
		return "riposo lungo"
	case vero(r, "reset-alba"):
		return "alba"
	}
	return ""
}

func (c *calcolo) risorsa(r doc, f fonte) {
	nome := testo(r, "nome")
	if nome == "" {
		return
	}
	nuova := RisorsaScheda{Nome: nome, Massimo: intero(r, "valore-massimo"), Origine: f.origine(), Recupero: recuperoRisorsa(r)}
	// il massimo da una formula (esito 89): modificatore di caratteristica con
	// il suo minimo, bonus di competenza, valore fisso che cresce col livello
	if fm := oggetto(r, "formula-valore-massimo"); fm != nil {
		if v, ok := c.massimoDaFormula(fm, f); ok {
			nuova.Massimo = v
		}
	}
	for i, esistente := range c.scheda.Risorse {
		if strings.EqualFold(esistente.Nome, nome) && esistente.Origine.Tipo == f.tipo && esistente.Origine.Nome == f.nome {
			c.scheda.Risorse[i] = nuova // la riga del livello più alto sostituisce le precedenti
			return
		}
	}
	c.scheda.Risorse = append(c.scheda.Risorse, nuova)
}

// valore mette in scheda un valore della tabella della classe (esito 78): un
// intero ("2") o un dado ("1d8"). Come per le risorse, vale la riga del
// livello raggiunto.
func (c *calcolo) valore(v doc, f fonte) {
	nome := testo(v, "nome")
	if nome == "" {
		return
	}
	var valore string
	if dado := testo(v, "tipo-dado"); dado != "" {
		n := intero(v, "numero-dadi")
		if n < 1 {
			n = 1
		}
		valore = fmt.Sprintf("%d%s", n, dado)
	} else if _, ok := numero(v, "valore"); ok {
		valore = fmt.Sprint(intero(v, "valore"))
	} else {
		return
	}
	nuovo := ValoreScheda{Nome: nome, Valore: valore, Origine: f.origine()}
	for i, esistente := range c.scheda.Valori {
		if strings.EqualFold(esistente.Nome, nome) && esistente.Origine.Tipo == f.tipo && esistente.Origine.Nome == f.nome {
			c.scheda.Valori[i] = nuovo
			return
		}
	}
	c.scheda.Valori = append(c.scheda.Valori, nuovo)
}

// tratti mette in scheda i tratti di una fonte e ne applica gli effetti.
func (c *calcolo) tratti(f fonte, tratti []doc) {
	for _, t := range tratti {
		strutturato := trattoStrutturato(t)
		if f.tipo == "Classe" || f.tipo == "Sottoclasse" {
			chiave := strings.ToLower(strings.TrimSpace(testo(t, "nome")))
			c.nomiPrivilegi[chiave] = append(c.nomiPrivilegi[chiave], len(c.scheda.Privilegi))
		}
		tipoAzione := testo(t, "tipo-azione")
		if tipoAzione == "Nessuna" {
			tipoAzione = ""
		}
		c.scheda.Privilegi = append(c.scheda.Privilegi, PrivilegioScheda{Nome: testo(t, "nome"), Origine: f.origine(),
			Descrizione: testo(t, "descrizione"), Sintesi: testo(t, "sintesi"), TipoAzione: tipoAzione,
			Strutturato: strutturato, RegolaMulticlasse: testo(t, "regola-multiclasse")})
		indice := len(c.scheda.Privilegi) - 1
		c.scheda.Copertura.Privilegi++
		if !strutturato {
			c.scheda.Copertura.PrivilegiSoloTesto++
		}
		// effetti, risorse, incantesimi; attacchi, cure, azioni, prove e
		// ingredienti alla fine. Prima gli incantesimi del tratto, poi le
		// scelte (che possono sostituirli)
		c.benefici(f, t, nil, indice, testo(t, "condizione-applicazione"))
		for _, s := range elenco(t, "scelte") {
			c.scelta(f, t, s, indice)
		}
	}
}

// ---------------------------------------------------------------------------
// Competenze della classe (il catalogo le dà a parole, in poche forme fisse)
// ---------------------------------------------------------------------------

func competenzeArmature(testoClasse string) []string {
	t := strings.ToLower(testoClasse)
	var out []string
	for _, c := range []struct{ parola, nome string }{{"legger", "Leggera"}, {"medi", "Media"}, {"pesant", "Pesante"}, {"scud", "Scudo"}} {
		if strings.Contains(t, c.parola) {
			out = append(out, c.nome)
		}
	}
	return out
}

// categorieArmature: le categorie di armatura delle competenze di una classe,
// dall'elenco se c'è, altrimenti dalla frase.
func categorieArmature(competenze doc) []string {
	if _, strutturate := competenze["categorie-armature"]; strutturate {
		return stringhe(competenze, "categorie-armature")
	}
	return competenzeArmature(testo(competenze, "armature"))
}

// competenteNellArma dice se le competenze della classe coprono l'arma: dagli
// elenchi (categorie-armi, proprietà-armi-da-guerra) se ci sono, altrimenti
// dalla frase. ok è false se la frase non è in una delle forme note.
func competenteNellArma(competenze doc, categoria string, proprieta []string) (competente, ok bool) {
	if _, strutturate := competenze["categorie-armi"]; !strutturate {
		return competenteArma(testo(competenze, "armi"), categoria, proprieta)
	}
	if !contiene(stringhe(competenze, "categorie-armi"), categoria) {
		return false, true
	}
	richieste := stringhe(competenze, "proprietà-armi-da-guerra")
	if categoria != "Marziale" || len(richieste) == 0 {
		return true, true
	}
	for _, voluta := range richieste {
		for _, p := range proprieta {
			if strings.EqualFold(p, voluta) {
				return true, true
			}
		}
	}
	return false, true
}

var reProprietaArmi = regexp.MustCompile(`con la proprietà (\S+)(?: o (\S+))?`)

// competenteArma dice se la frase delle competenze della classe copre
// l'arma. ok è false se la frase non è in una delle forme note.
func competenteArma(frase string, categoria string, proprieta []string) (competente, ok bool) {
	t := strings.ToLower(strings.TrimSpace(frase))
	if t == "" || t == "nessuno" || t == "nessuna" {
		return false, true
	}
	if !strings.HasPrefix(t, "armi semplici") {
		return false, false
	}
	if categoria == "Semplice" {
		return true, true
	}
	resto := strings.TrimPrefix(t, "armi semplici")
	switch {
	case resto == "":
		return false, true
	case resto == " e da guerra" || resto == " e armi da guerra":
		return true, true
	case strings.HasPrefix(resto, " e armi da guerra con la proprietà "):
		m := reProprietaArmi.FindStringSubmatch(resto)
		if m == nil {
			return false, false
		}
		for _, voluta := range m[1:] {
			if voluta != "" && contiene(proprieta, voluta) {
				return true, true
			}
		}
		return false, true
	}
	return false, false
}

// ---------------------------------------------------------------------------
// Equipaggiamento
// ---------------------------------------------------------------------------

// padronanzaArmi: il personaggio può usare le maestrie delle armi (ha un
// privilegio «Padronanza d'armi», da qualsiasi fonte)
func (c *calcolo) padronanzaArmi() bool {
	for _, p := range c.scheda.Privilegi {
		if strings.Contains(strings.ToLower(p.Nome), "padronanza d") {
			return true
		}
	}
	return false
}

// azioneOggetto mette tra i privilegi della scheda un'azione data da un
// oggetto in uso (un effetto con tipo-azione, una cura): nome, descrizione
// con il costo in cariche, tipo di azione (Azione se non è indicato).
func (c *calcolo) azioneOggetto(nomeOggetto, idOggetto string, em doc, nome, descrizione, tipoAzione string) {
	if nome = strings.TrimSpace(nome); nome == "" {
		if nome = strings.TrimSpace(testo(em, "nome")); nome == "" {
			nome = nomeOggetto
		}
	}
	if n := strings.TrimSpace(testo(em, "nome")); n != "" {
		nome = n
	}
	if tipoAzione == "" {
		tipoAzione = "Azione"
	}
	if ca, ok := numero(em, "cariche-da-spendere"); ok && ca > 0 {
		costo := fmt.Sprintf("%d cariche", int(ca))
		if int(ca) == 1 {
			costo = "1 carica"
		}
		descrizione = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(descrizione), ".") + " (" + costo + ").")
	}
	c.scheda.Privilegi = append(c.scheda.Privilegi, PrivilegioScheda{Nome: nome, Origine: Origine{Tipo: "Oggetto", ID: idOggetto, Nome: nomeOggetto},
		Descrizione: descrizione, Sintesi: descrizione, TipoAzione: tipoAzione, Strutturato: true})
}

// testoCura: la cura in parole («Recupera 2d4 + 2 PF.», «Ottiene 10 PF temporanei.»)
func testoCura(cura doc) string {
	quanto := ""
	if n := intero(cura, "numero-di-dadi"); n > 0 && testo(cura, "tipo-di-dado") != "" {
		quanto = fmt.Sprintf("%d%s", n, testo(cura, "tipo-di-dado"))
		if b := intero(cura, "bonus"); b != 0 {
			quanto += " " + conSegno(b)
		}
	} else if v := intero(cura, "valore"); v > 0 {
		quanto = fmt.Sprint(v)
	}
	if quanto == "" {
		return strings.TrimSpace(testo(cura, "descrizione"))
	}
	if vero(cura, "punti-ferita-temporanei") {
		return "Ottiene " + quanto + " PF temporanei."
	}
	return "Recupera " + quanto + " PF."
}

// nomeArmaDaID: un id di arma come si legge tra le competenze
// («spada-lunga-dnd-2024» → «spada lunga»; le armi semplici per nome)
func nomeArmaDaID(id string) string {
	if id == "categoria:semplice" {
		return "armi semplici"
	}
	n := strings.TrimSuffix(id, "-dnd-2024")
	return strings.ReplaceAll(n, "-", " ")
}

// competenteArmaExtra: una competenza in quell'arma (o nelle armi semplici)
// data da tratti e scelte
func (c *calcolo) competenteArmaExtra(arma *armaInUso) bool {
	if len(c.armiExtra) == 0 {
		return false
	}
	if arma.categoria == "Semplice" && c.armiExtra["categoria:semplice"] {
		return true
	}
	for _, id := range arma.ids {
		if id != "" && c.armiExtra[strings.ToLower(id)] {
			return true
		}
	}
	return c.armiExtra[strings.ToLower(arma.nome)]
}

type armaInUso struct {
	nome, categoria, tipo string
	// ids: l'oggetto e, se c'è, il suo oggetto base (per la competenza in una
	// singola arma: una spada vorpal costruita su una spada lunga è una spada lunga)
	ids []string
	// idMaestria: la maestria dell'arma (Arma.id-maestria)
	idMaestria string
	danno                 []doc
	proprieta             []string
	descrizioni           []string
	bonusColpire          int
	bonusDanno            int
	danniExtra            []string // dadi in più dell'arma magica («2d6 Fuoco»)
}

type armaturaInUso struct {
	nome, categoria string
	valore          int
}

func (s *service) equipaggiamento(ctx context.Context, c *calcolo) ([]*armaInUso, *armaturaInUso, *armaturaInUso, error) {
	var armi []*armaInUso
	var armatura, scudo *armaturaInUso
	inSintonia := 0
	for _, posseduto := range c.p.Equipaggiamento {
		ogg, err := s.catalogo.Leggi(ctx, GenereOggetto, posseduto.IDOggetto)
		if err != nil {
			return nil, nil, nil, err
		}
		if ogg == nil {
			return nil, nil, nil, errRichiesta("oggetto %q non trovato", posseduto.IDOggetto)
		}
		quantita := posseduto.Quantita
		if quantita < 1 {
			quantita = 1
		}
		voce := OggettoScheda{ID: posseduto.IDOggetto, Nome: testo(ogg, "nome"), Quantita: quantita,
			Equipaggiato: posseduto.Equipaggiato, InSintonia: posseduto.InSintonia, Posto: posseduto.Posto}
		magia := oggetto(ogg, "proprietà-magiche")
		statistiche := oggetto(ogg, "proprieta")
		// un'arma o un'armatura magica prende le statistiche dal suo oggetto base
		if basi := stringhe(magia, "oggetti-base"); len(basi) > 0 {
			switch {
			case posseduto.IDOggettoBase == "" && len(basi) == 1:
				posseduto.IDOggettoBase = basi[0]
			case posseduto.IDOggettoBase == "":
				c.avviso("%s: va indicato su quale oggetto base è costruito (id-oggetto-base); senza, non se ne calcolano le statistiche", voce.Nome)
			case !contiene(basi, posseduto.IDOggettoBase):
				return nil, nil, nil, errRichiesta("%s non può avere come oggetto base %q", voce.Nome, posseduto.IDOggettoBase)
			}
			if posseduto.IDOggettoBase != "" {
				base, err := s.catalogo.Leggi(ctx, GenereOggetto, posseduto.IDOggettoBase)
				if err != nil {
					return nil, nil, nil, err
				}
				if base == nil {
					return nil, nil, nil, errRichiesta("oggetto base %q non trovato", posseduto.IDOggettoBase)
				}
				voce.NomeBase = testo(base, "nome")
				statistiche = oggetto(base, "proprieta")
			}
		} else if posseduto.IDOggettoBase != "" {
			return nil, nil, nil, errRichiesta("%s non ha un oggetto base", voce.Nome)
		}
		c.scheda.Equipaggiamento = append(c.scheda.Equipaggiamento, voce)

		richiedeSintonia := vero(magia, "richiede-sintonia")
		if posseduto.InSintonia {
			inSintonia++
		}
		attivo := posseduto.Equipaggiato && (!richiedeSintonia || posseduto.InSintonia)
		if posseduto.Equipaggiato && richiedeSintonia && !posseduto.InSintonia {
			c.avviso("%s richiede sintonia: senza, i suoi effetti magici non valgono", voce.Nome)
		}
		var arma *armaInUso
		if posseduto.Equipaggiato {
			if a := oggetto(statistiche, "arma"); a != nil {
				arma = &armaInUso{nome: voce.Nome, categoria: testo(a, "categoria"), tipo: testo(a, "tipo"), danno: elenco(a, "danno"),
					ids: []string{posseduto.IDOggetto, posseduto.IDOggettoBase}, idMaestria: testo(a, "id-maestria")}
				for _, pr := range elenco(a, "proprieta") {
					arma.proprieta = append(arma.proprieta, testo(pr, "nome-proprieta"))
					if d := testo(pr, "descrizione"); d != "" {
						arma.descrizioni = append(arma.descrizioni, d)
					} else {
						arma.descrizioni = append(arma.descrizioni, strings.ToLower(testo(pr, "nome-proprieta")))
					}
				}
				armi = append(armi, arma)
			}
			if a := oggetto(statistiche, "armatura"); a != nil {
				in := &armaturaInUso{nome: voce.Nome, categoria: testo(a, "categoria"), valore: intero(oggetto(a, "classe-armatura"), "valore")}
				switch {
				case in.categoria == "Scudo" && scudo == nil:
					scudo = in
				case in.categoria == "Scudo":
					c.avviso("più di uno scudo equipaggiato: vale il primo (%s)", scudo.nome)
				case armatura == nil:
					armatura = in
				default:
					c.avviso("più di un'armatura equipaggiata: vale la prima (%s)", armatura.nome)
				}
			}
		}
		if attivo {
			f := fonte{tipo: "Oggetto", id: posseduto.IDOggetto, nome: voce.Nome}
			// le cariche dell'oggetto: una risorsa con le sue caselle
			if cariche := oggetto(magia, "cariche"); cariche != nil {
				r := doc{}
				for k, v := range cariche {
					r[k] = v
				}
				if testo(r, "nome") == "" {
					r["nome"] = "Cariche (" + voce.Nome + ")"
				}
				c.risorsa(r, f)
			}
			for _, em := range elenco(magia, "effetti-magici") {
				effetto := oggetto(em, "effetto-magico")
				// una cura (pozione, oggetto che guarisce) e un effetto che si
				// attiva con un'azione: privilegi dell'oggetto, nel turno della scheda
				if testo(em, "effetto-magico-tipo") == "Cura" {
					if cura := oggetto(em, "cura"); cura != nil {
						c.azioneOggetto(voce.Nome, posseduto.IDOggetto, em, testo(cura, "nome"), testoCura(cura), testo(cura, "tipo-di-azione"))
					}
					continue
				}
				if testo(effetto, "tipo-elemento") == "effetto" && testo(em, "tipo-azione") != "" {
					c.azioneOggetto(voce.Nome, posseduto.IDOggetto, em, testo(effetto, "nome"), testo(effetto, "descrizione"), testo(em, "tipo-azione"))
					continue
				}
				if testo(effetto, "tipo-elemento") == "effetto" {
					c.applicaEffetti(f, []doc{effetto}, "", arma)
				}
				// gli incantesimi che l'oggetto lancia: diventano attacchi se fanno danni
				if testo(em, "effetto-magico-tipo") == "Incantesimo" && testo(effetto, "id-incantesimo") != "" {
					io := incantesimoOggetto{id: testo(effetto, "id-incantesimo"), oggetto: voce.Nome, nota: testo(effetto, "nota"),
						haCariche: oggetto(magia, "cariche") != nil}
					if cd, ok := numero(effetto, "classe-difficoltà"); ok {
						n := int(cd)
						io.cd = &n
					}
					if ca, ok := numero(em, "cariche-da-spendere"); ok {
						n := int(ca)
						io.cariche = &n
					}
					c.incOggetti = append(c.incOggetti, io)
				}
			}
		}
	}
	if inSintonia > 3 {
		c.avviso("%d oggetti in sintonia: il massimo è 3", inSintonia)
	}
	return armi, armatura, scudo, nil
}

// ---------------------------------------------------------------------------
// Calcolo
// ---------------------------------------------------------------------------

var reLivelloNelNome = regexp.MustCompile(`\((\d+)º livello\)`)

func (s *service) leggi(ctx context.Context, genere, id, cosa string) (doc, error) {
	d, err := s.catalogo.Leggi(ctx, genere, id)
	if err != nil {
		return nil, err
	}
	if d == nil {
		return nil, errRichiesta("%s %q non trovata", cosa, id)
	}
	return d, nil
}

func gittataIncantesimo(g doc) string {
	if g == nil {
		return ""
	}
	if d, ok := numero(g, "distanza"); ok {
		return strings.TrimSpace(strconv.FormatFloat(d, 'f', -1, 64) + " " + testo(g, "unità-di-misura"))
	}
	// gittata normale dello schema GittataIncantesimo: distanza-massima (la
	// minima, quando c'è, è 0); prima si leggeva solo «distanza» e la gittata
	// degli incantesimi a distanza restava vuota
	if d, ok := numero(g, "distanza-massima"); ok {
		return strings.TrimSpace(strconv.FormatFloat(d, 'f', -1, 64) + " " + testo(g, "unità-di-misura"))
	}
	if t := testo(g, "distanza"); t != "" {
		return t
	}
	return testo(g, "descrizione")
}
