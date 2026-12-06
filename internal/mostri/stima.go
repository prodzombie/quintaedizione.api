package mostri

import (
	"context"
	"fmt"
	"math"
	"sort"
)

// Stima del grado sfida di un mostro (POST /mostri/stima-gs), con il metodo
// della DMG (GS difensivo e offensivo, poi la media) ma con i riferimenti
// ricavati dal catalogo: per ogni GS le mediane di PF, CA, danni a round,
// bonus per colpire e CD dei mostri dell'SRD. L'API non cambia mai il
// grado-sfida del mostro: la stima è un suggerimento.

// StimaGS è lo schema StimaGradoSfida.
type StimaGS struct {
	GradoSfida      float64  `json:"grado-sfida"`
	PuntiEsperienza int      `json:"punti-esperienza"`
	GSDifensivo     float64  `json:"gs-difensivo"`
	GSOffensivo     float64  `json:"gs-offensivo"`
	Passaggi        []string `json:"passaggi"`
	// GradoSfidaIndicato: il GS del mostro inviato, se c'è, e lo scarto in GS
	GradoSfidaIndicato *float64 `json:"grado-sfida-indicato,omitempty"`
	Scarto             *float64 `json:"scarto,omitempty"`
}

// PE per grado sfida (SRD 5.2, «Punti esperienza per grado sfida»)
var peGS = map[float64]int{0: 10, 0.125: 25, 0.25: 50, 0.5: 100, 1: 200, 2: 450, 3: 700, 4: 1100, 5: 1800, 6: 2300, 7: 2900, 8: 3900,
	9: 5000, 10: 5900, 11: 7200, 12: 8400, 13: 10000, 14: 11500, 15: 13000, 16: 15000, 17: 18000, 18: 20000, 19: 22000, 20: 25000,
	21: 33000, 22: 41000, 23: 50000, 24: 62000, 25: 75000, 26: 90000, 27: 105000, 28: 120000, 29: 135000, 30: 155000}

func testoGS(g float64) string {
	switch g {
	case 0.125:
		return "1/8"
	case 0.25:
		return "1/4"
	case 0.5:
		return "1/2"
	}
	return fmt.Sprintf("%g", g)
}

// moltiplicatorePF: i PF effettivi di un mostro con molte resistenze o
// immunità ai danni (la DMG li moltiplica; più ai GS bassi)
func moltiplicatorePF(m Mostro, gsBase float64) (float64, string) {
	res, imm := 0, 0
	for _, d := range m.Resistenze {
		if d.TipoDanno != nil {
			res++
		}
	}
	for _, d := range m.Immunità {
		if d.TipoDanno != nil {
			imm++
		}
	}
	switch {
	case imm >= 3 && gsBase <= 10:
		return 2, fmt.Sprintf("%d immunità ai danni: PF effettivi ×2", imm)
	case imm >= 3:
		return 1.5, fmt.Sprintf("%d immunità ai danni: PF effettivi ×1,5", imm)
	case res >= 3 && gsBase <= 4:
		return 2, fmt.Sprintf("%d resistenze: PF effettivi ×2", res)
	case res >= 3 && gsBase <= 10:
		return 1.5, fmt.Sprintf("%d resistenze: PF effettivi ×1,5", res)
	case res >= 3:
		return 1.25, fmt.Sprintf("%d resistenze: PF effettivi ×1,25", res)
	}
	return 1, ""
}

// vicino: l'indice del GS con la mediana più vicina al valore
func vicino(rif []StatisticaGS, valore float64, mediana func(StatisticaGS) (float64, bool)) int {
	best, dist := 0, math.Inf(1)
	for i, s := range rif {
		if v, ok := mediana(s); ok {
			if d := math.Abs(v - valore); d < dist {
				best, dist = i, d
			}
		}
	}
	return best
}

func limita(i, n int) int {
	if i < 0 {
		return 0
	}
	if i >= n {
		return n - 1
	}
	return i
}

// passiGS: di quanti GS si sposta la stima per uno scarto (2 punti = 1 GS)
func passiGS(scarto float64) int { return int(scarto / 2) }

func stimaConRiferimento(m Mostro, rif []StatisticaGS) (StimaGS, error) {
	if len(rif) == 0 {
		return StimaGS{}, fmt.Errorf("mostri.StimaGS: nessun mostro di riferimento nel catalogo")
	}
	p, _ := profiloDi(Mostro{GradoSfida: new(float64), ClasseArmatura: m.ClasseArmatura, PuntiFerita: m.PuntiFerita, Attacchi: m.Attacchi, Azioni: m.Azioni, BonusCompetenza: m.BonusCompetenza})
	var passi []string
	// difensivo: PF effettivi, poi la CA rispetto alla mediana
	iPF := vicino(rif, p.pf, func(s StatisticaGS) (float64, bool) { return s.PuntiFerita.Mediana, s.PuntiFerita.Mediana > 0 })
	molt, perché := moltiplicatorePF(m, rif[iPF].GradoSfida)
	pfEff := p.pf * molt
	if molt != 1 {
		passi = append(passi, perché)
		iPF = vicino(rif, pfEff, func(s StatisticaGS) (float64, bool) { return s.PuntiFerita.Mediana, s.PuntiFerita.Mediana > 0 })
	}
	passi = append(passi, fmt.Sprintf("PF effettivi %g: come la mediana del GS %s (%g)", math.Round(pfEff), testoGS(rif[iPF].GradoSfida), rif[iPF].PuntiFerita.Mediana))
	dCA := p.ca - rif[iPF].ClasseArmatura.Mediana
	iDif := limita(iPF+passiGS(dCA), len(rif))
	if iDif != iPF {
		passi = append(passi, fmt.Sprintf("CA %g contro la mediana %g del GS %s: GS difensivo %s", p.ca, rif[iPF].ClasseArmatura.Mediana, testoGS(rif[iPF].GradoSfida), testoGS(rif[iDif].GradoSfida)))
	} else {
		passi = append(passi, fmt.Sprintf("CA %g, vicina alla mediana %g: GS difensivo %s", p.ca, rif[iPF].ClasseArmatura.Mediana, testoGS(rif[iDif].GradoSfida)))
	}
	// offensivo: danni a round, poi bonus per colpire (o CD) rispetto alla mediana
	iDPR := vicino(rif, p.dpr, func(s StatisticaGS) (float64, bool) { return s.DanniARound.Mediana, true })
	passi = append(passi, fmt.Sprintf("danni a round %g: come la mediana del GS %s (%g)", math.Round(p.dpr*10)/10, testoGS(rif[iDPR].GradoSfida), rif[iDPR].DanniARound.Mediana))
	iOff := iDPR
	r := rif[iDPR]
	switch {
	case p.bonus != nil && r.BonusAttacco != nil:
		iOff = limita(iDPR+passiGS(*p.bonus-r.BonusAttacco.Mediana), len(rif))
		passi = append(passi, fmt.Sprintf("bonus per colpire %+g contro la mediana %+g: GS offensivo %s", *p.bonus, r.BonusAttacco.Mediana, testoGS(rif[iOff].GradoSfida)))
	case p.cd != nil && r.ClasseDifficolta != nil:
		iOff = limita(iDPR+passiGS(*p.cd-r.ClasseDifficolta.Mediana), len(rif))
		passi = append(passi, fmt.Sprintf("CD %g contro la mediana %g: GS offensivo %s", *p.cd, r.ClasseDifficolta.Mediana, testoGS(rif[iOff].GradoSfida)))
	default:
		passi = append(passi, fmt.Sprintf("nessun attacco con bonus o CD: GS offensivo %s dai soli danni", testoGS(rif[iOff].GradoSfida)))
	}
	// la media dei due, sugli indici della scala dei GS
	i := limita(int(math.Round(float64(iDif+iOff)/2)), len(rif))
	out := StimaGS{GradoSfida: rif[i].GradoSfida, PuntiEsperienza: peGS[rif[i].GradoSfida], GSDifensivo: rif[iDif].GradoSfida, GSOffensivo: rif[iOff].GradoSfida}
	passi = append(passi, fmt.Sprintf("media di GS difensivo %s e offensivo %s: GS %s (%d PE)", testoGS(out.GSDifensivo), testoGS(out.GSOffensivo), testoGS(out.GradoSfida), out.PuntiEsperienza))
	out.Passaggi = passi
	if m.GradoSfida != nil {
		g := *m.GradoSfida
		out.GradoSfidaIndicato = &g
		scarto := float64(indiceGS(rif, out.GradoSfida) - indiceGS(rif, g))
		out.Scarto = &scarto
	}
	return out, nil
}

// indiceGS: la posizione del GS nella scala del riferimento (il più vicino)
func indiceGS(rif []StatisticaGS, g float64) int {
	i := sort.Search(len(rif), func(i int) bool { return rif[i].GradoSfida >= g })
	return limita(i, len(rif))
}

// StimaGS stima il grado sfida di un mostro con i riferimenti del catalogo.
func (a *Analisi) StimaGS(ctx context.Context, m Mostro) (*StimaGS, error) {
	_, rif, err := a.catalogo(ctx)
	if err != nil {
		return nil, err
	}
	s, err := stimaConRiferimento(m, rif)
	if err != nil {
		return nil, err
	}
	return &s, nil
}
