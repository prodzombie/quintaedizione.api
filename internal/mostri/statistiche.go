package mostri

import (
	"context"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"quintaedizione.api/internal/common/effetti"
)

// Statistiche dei mostri del catalogo per grado sfida (GET
// /mostri/statistiche) e stima del GS di un mostro (POST /mostri/stima-gs).
// La DMG 2024 e l'SRD 5.2 non hanno più la tabella «statistiche per GS»: le
// mediane e gli intervalli si ricavano dal catalogo, e migliorano se il
// catalogo cresce.

// Intervallo: minimo, mediana e massimo di un valore tra i mostri di un GS.
type Intervallo struct {
	Minimo  float64 `json:"minimo"`
	Mediana float64 `json:"mediana"`
	Massimo float64 `json:"massimo"`
}

// RiferimentoMostroEsempio: un mostro del catalogo che ha la voce.
type RiferimentoMostroEsempio struct {
	ID   string `json:"id"`
	Nome string `json:"nome"`
}

// Frequenza: quanti mostri del GS hanno la voce (frazione tra 0 e 1).
type Frequenza struct {
	Nome      string                    `json:"nome"`
	Frequenza float64                   `json:"frequenza"`
	Esempio   *RiferimentoMostroEsempio `json:"esempio,omitempty"`
}

// StatisticaGS è lo schema StatisticaGradoSfida.
type StatisticaGS struct {
	GradoSfida         float64     `json:"grado-sfida"`
	TipoCreatura       *string     `json:"tipo-creatura,omitempty"`
	NumeroMostri       int         `json:"numero-mostri"`
	BonusCompetenza    int         `json:"bonus-competenza"`
	ClasseArmatura     Intervallo  `json:"classe-armatura"`
	PuntiFerita        Intervallo  `json:"punti-ferita"`
	DanniARound        Intervallo  `json:"danni-a-round"`
	BonusAttacco       *Intervallo `json:"bonus-attacco,omitempty"`
	ClasseDifficolta   *Intervallo `json:"classe-difficoltà,omitempty"`
	TiriSalvezza       []Frequenza `json:"tiri-salvezza-competenti"`
	Sensi              []Frequenza `json:"sensi"`
	Velocita           []Frequenza `json:"velocità"`
	Resistenze         []Frequenza `json:"resistenze"`
	Immunita           []Frequenza `json:"immunità"`
	ImmunitaCondizioni []Frequenza `json:"immunità-condizioni"`
	Tratti             []Frequenza `json:"tratti"`
	Azioni             []Frequenza `json:"azioni"`
}

// RispostaStatistiche è lo schema StatisticheMostri.
type RispostaStatistiche struct {
	Statistiche []StatisticaGS `json:"statistiche"`
}

// --- profilo di un mostro: i valori che entrano nelle statistiche ----------------------

type profilo struct {
	gs, ca, pf, dpr float64
	bonus, cd       *float64
	bc              int
}

var reFacce = regexp.MustCompile(`\d+`)

// danniAttacco: i danni medi di un attacco (tiro per colpire o tiro salvezza fallito)
func danniAttacco(a effetti.Attacco) float64 {
	if a.EffettoAttacco == nil {
		return 0
	}
	media := func(n *int32, dado *string, bonus *int32) float64 {
		v := 0.0
		if n != nil && dado != nil {
			if f, err := strconv.Atoi(reFacce.FindString(*dado)); err == nil {
				v += float64(*n) * float64(f+1) / 2
			}
		}
		if bonus != nil {
			v += float64(*bonus)
		}
		return v
	}
	tot := 0.0
	for _, d := range a.EffettoAttacco.Danni {
		var dado *string
		if d.TipoDiDado != nil {
			s := string(*d.TipoDiDado)
			dado = &s
		}
		tot += media(d.NumeroDiDadi, dado, d.Bonus)
	}
	if ts := a.EffettoAttacco.TiroSalvezza; ts != nil {
		for _, e := range ts.Fallimento.Effetto {
			if d := e.Danno; d != nil {
				var dado *string
				if d.TipoDiDado != nil {
					s := string(*d.TipoDiDado)
					dado = &s
				}
				tot += media(d.NumeroDiDadi, dado, d.Bonus)
			}
		}
	}
	return tot
}

func nomeDi(a effetti.Attacco) string {
	if a.Nome != nil {
		return *a.Nome
	}
	return ""
}

// profiloDi: i valori del mostro. Danni a round: il multiattacco migliore o
// l'attacco migliore; un attacco che consuma una risorsa (ricarica, usi)
// conta per un round su tre. Bonus per colpire e CD: i più alti.
func profiloDi(m Mostro) (profilo, bool) {
	if m.GradoSfida == nil {
		return profilo{}, false
	}
	p := profilo{gs: *m.GradoSfida, ca: float64(m.ClasseArmatura), bc: m.BonusCompetenza}
	if m.PuntiFerita != nil {
		p.pf = float64(*m.PuntiFerita)
	}
	perNome := map[string]effetti.Attacco{}
	perID := map[string]effetti.Attacco{}
	migliore, limitato := 0.0, 0.0
	for _, a := range m.Attacchi {
		perNome[strings.ToLower(nomeDi(a))] = a
		if a.ID != "" {
			perID[a.ID] = a
		}
		d := danniAttacco(a)
		if a.ConsumoRisorsa != nil {
			limitato = math.Max(limitato, d)
		} else {
			migliore = math.Max(migliore, d)
		}
		if a.EffettoAttacco != nil && a.EffettoAttacco.TiroSalvezza != nil {
			if cd := a.EffettoAttacco.TiroSalvezza.ClasseDifficolta; cd != nil {
				v := float64(*cd)
				if p.cd == nil || v > *p.cd {
					p.cd = &v
				}
			}
		} else if a.Bonus != nil {
			v := float64(*a.Bonus)
			if p.bonus == nil || v > *p.bonus {
				p.bonus = &v
			}
		}
	}
	for _, az := range m.Azioni {
		if az.Multiattacco == nil {
			continue
		}
		for _, c := range az.Multiattacco.Combinazioni {
			tot := 0.0
			for _, e := range c.Attacchi {
				a, ok := effetti.Attacco{}, false
				if e.IDAttacco != nil {
					a, ok = perID[*e.IDAttacco]
				}
				if !ok {
					a, ok = perNome[strings.ToLower(e.Nome)]
				}
				if !ok {
					continue
				}
				n := 1.0
				if e.Numero != nil {
					n = float64(*e.Numero)
				}
				tot += n * danniAttacco(a)
			}
			migliore = math.Max(migliore, tot)
		}
	}
	p.dpr = migliore
	if limitato > migliore {
		p.dpr = (limitato + 2*migliore) / 3
	}
	return p, true
}

// --- calcolo -------------------------------------------------------------------------------------

func intervallo(v []float64) Intervallo {
	if len(v) == 0 {
		return Intervallo{}
	}
	s := append([]float64{}, v...)
	sort.Float64s(s)
	med := s[len(s)/2]
	if len(s)%2 == 0 {
		med = (s[len(s)/2-1] + s[len(s)/2]) / 2
	}
	arr := func(x float64) float64 { return math.Round(x*10) / 10 }
	return Intervallo{Minimo: arr(s[0]), Mediana: arr(med), Massimo: arr(s[len(s)-1])}
}

var reTraParentesi = regexp.MustCompile(`\s*\(.*\)\s*$`)

// conteggio raccoglie le frequenze di nomi, con un mostro di esempio
type conteggio struct {
	n       map[string]int
	esempio map[string]RiferimentoMostroEsempio
	ordine  []string
}

func nuovoConteggio() *conteggio {
	return &conteggio{n: map[string]int{}, esempio: map[string]RiferimentoMostroEsempio{}}
}

func (c *conteggio) aggiungi(nome string, m Mostro, visti map[string]bool) {
	nome = strings.TrimSpace(reTraParentesi.ReplaceAllString(nome, ""))
	if nome == "" || visti[strings.ToLower(nome)] {
		return
	}
	visti[strings.ToLower(nome)] = true
	if _, ok := c.n[nome]; !ok {
		c.ordine = append(c.ordine, nome)
		c.esempio[nome] = RiferimentoMostroEsempio{ID: m.ID, Nome: m.Nome}
	}
	c.n[nome]++
}

// frequenze: le voci più frequenti (al più max), con almeno minimo mostri
func (c *conteggio) frequenze(totale, max, minimo int, conEsempio bool) []Frequenza {
	out := []Frequenza{}
	for _, nome := range c.ordine {
		if c.n[nome] < minimo {
			continue
		}
		f := Frequenza{Nome: nome, Frequenza: math.Round(float64(c.n[nome])/float64(totale)*100) / 100}
		if conEsempio {
			e := c.esempio[nome]
			f.Esempio = &e
		}
		out = append(out, f)
	}
	sort.SliceStable(out, func(a, b int) bool { return out[a].Frequenza > out[b].Frequenza })
	if len(out) > max {
		out = out[:max]
	}
	return out
}

// calcolaStatistiche: una voce per ogni GS (con tipo, solo i mostri di quel tipo)
func calcolaStatistiche(mostri []Mostro, tipo string) []StatisticaGS {
	gruppi := map[float64][]Mostro{}
	for _, m := range mostri {
		if m.GradoSfida == nil || (tipo != "" && string(m.TipoCreatura) != tipo) {
			continue
		}
		gruppi[*m.GradoSfida] = append(gruppi[*m.GradoSfida], m)
	}
	gs := make([]float64, 0, len(gruppi))
	for g := range gruppi {
		gs = append(gs, g)
	}
	sort.Float64s(gs)
	out := make([]StatisticaGS, 0, len(gs))
	for _, g := range gs {
		out = append(out, statisticaDi(g, gruppi[g], tipo))
	}
	return out
}

func statisticaDi(g float64, gruppo []Mostro, tipo string) StatisticaGS {
	var ca, pf, dpr, bonus, cd []float64
	bc := map[int]int{}
	ts, sensi, vel, res, imm, immC, tratti, azioni := nuovoConteggio(), nuovoConteggio(), nuovoConteggio(), nuovoConteggio(), nuovoConteggio(), nuovoConteggio(), nuovoConteggio(), nuovoConteggio()
	for _, m := range gruppo {
		p, _ := profiloDi(m)
		ca = append(ca, p.ca)
		if p.pf > 0 {
			pf = append(pf, p.pf)
		}
		dpr = append(dpr, p.dpr)
		if p.bonus != nil {
			bonus = append(bonus, *p.bonus)
		}
		if p.cd != nil {
			cd = append(cd, *p.cd)
		}
		bc[m.BonusCompetenza]++
		visti := map[string]bool{}
		for _, c := range m.Caratteristiche {
			if c.TiroSalvezza != nil && *c.TiroSalvezza != c.Modificatore {
				ts.aggiungi(string(c.Caratteristica), m, visti)
			}
		}
		visti = map[string]bool{}
		for _, s := range m.Sensi {
			if !strings.HasPrefix(strings.ToLower(s.Nome), "percezione passiva") {
				sensi.aggiungi(s.Nome, m, visti)
			}
		}
		visti = map[string]bool{}
		for _, v := range m.Velocità {
			if string(v.Tipo) != "Corsa" {
				vel.aggiungi(string(v.Tipo), m, visti)
			}
		}
		visti = map[string]bool{}
		for _, d := range m.Resistenze {
			if d.TipoDanno != nil {
				res.aggiungi(string(*d.TipoDanno), m, visti)
			}
		}
		visti, vistiC := map[string]bool{}, map[string]bool{}
		for _, d := range m.Immunità {
			if d.TipoDanno != nil {
				imm.aggiungi(string(*d.TipoDanno), m, visti)
			}
			if d.TipoCondizione != nil {
				immC.aggiungi(string(*d.TipoCondizione), m, vistiC)
			}
		}
		visti = map[string]bool{}
		for _, t := range m.Tratti {
			tratti.aggiungi(t.Nome, m, visti)
		}
		visti = map[string]bool{}
		for _, a := range m.Azioni {
			azioni.aggiungi(a.Nome, m, visti)
		}
	}
	n := len(gruppo)
	s := StatisticaGS{GradoSfida: g, NumeroMostri: n, ClasseArmatura: intervallo(ca), PuntiFerita: intervallo(pf), DanniARound: intervallo(dpr)}
	if tipo != "" {
		s.TipoCreatura = &tipo
	}
	// il bonus di competenza più frequente
	for v, c := range bc {
		if c > bc[s.BonusCompetenza] || (c == bc[s.BonusCompetenza] && v > s.BonusCompetenza) {
			s.BonusCompetenza = v
		}
	}
	if len(bonus) > 0 {
		i := intervallo(bonus)
		s.BonusAttacco = &i
	}
	if len(cd) > 0 {
		i := intervallo(cd)
		s.ClasseDifficolta = &i
	}
	// con pochi mostri basta una volta, altrimenti almeno due
	minimo := 1
	if n >= 6 {
		minimo = 2
	}
	s.TiriSalvezza = ts.frequenze(n, 6, 1, false)
	s.Sensi = sensi.frequenze(n, 8, 1, false)
	s.Velocita = vel.frequenze(n, 4, 1, false)
	s.Resistenze = res.frequenze(n, 8, 1, false)
	s.Immunita = imm.frequenze(n, 8, 1, false)
	s.ImmunitaCondizioni = immC.frequenze(n, 8, 1, false)
	s.Tratti = tratti.frequenze(n, 12, minimo, true)
	s.Azioni = azioni.frequenze(n, 12, minimo, true)
	return s
}

// --- servizio con cache -------------------------------------------------------------------------

// Analisi calcola statistiche e stime dai mostri del catalogo, letti una volta
// e tenuti in memoria per un'ora (il catalogo cambia solo con la ricarica).
type Analisi struct {
	repo    Repository
	mu      sync.Mutex
	mostri  []Mostro
	letti   time.Time
	durata  time.Duration
	riferim []StatisticaGS // statistiche per GS di tutti i mostri: il riferimento della stima
}

func NewAnalisi(repo Repository) *Analisi { return &Analisi{repo: repo, durata: time.Hour} }

func (a *Analisi) catalogo(ctx context.Context) ([]Mostro, []StatisticaGS, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.mostri != nil && time.Since(a.letti) < a.durata {
		return a.mostri, a.riferim, nil
	}
	mostri, _, err := a.repo.FindAll(ctx, FiltriMostri{Limit: 5000})
	if err != nil {
		return nil, nil, fmt.Errorf("mostri.Analisi: %w", err)
	}
	a.mostri, a.letti = mostri, time.Now()
	a.riferim = calcolaStatistiche(mostri, "")
	return a.mostri, a.riferim, nil
}

// Statistiche per GS (tutti, o solo gs) e per tipo di creatura (o tutti).
func (a *Analisi) Statistiche(ctx context.Context, gs *float64, tipo string) (*RispostaStatistiche, error) {
	mostri, _, err := a.catalogo(ctx)
	if err != nil {
		return nil, err
	}
	tutte := calcolaStatistiche(mostri, tipo)
	out := []StatisticaGS{}
	for _, s := range tutte {
		if gs == nil || s.GradoSfida == *gs {
			out = append(out, s)
		}
	}
	return &RispostaStatistiche{Statistiche: out}, nil
}
