package mostri

import (
	"encoding/json"
	"math"
	"os"
	"sort"
	"strings"
	"testing"
)

func mostriDelSeed(t *testing.T) []Mostro {
	t.Helper()
	percorso := os.Getenv("SEED_JSON")
	if percorso == "" {
		percorso = "../../db/seed/primary/conforme_swagger.json"
	}
	testo, err := os.ReadFile(percorso)
	if err != nil {
		t.Skipf("seed non disponibile: %v", err)
	}
	var seed struct {
		Mostri []json.RawMessage `json:"mostri"`
	}
	if err := json.Unmarshal(testo, &seed); err != nil {
		t.Fatalf("seed non leggibile: %v", err)
	}
	var out []Mostro
	for _, r := range seed.Mostri {
		var m Mostro
		if err := json.Unmarshal(r, &m); err != nil {
			t.Fatalf("mostro non leggibile: %v", err)
		}
		out = append(out, m)
	}
	if len(out) == 0 {
		t.Skip("nessun mostro nel seed")
	}
	return out
}

// Statistiche: un valore per GS, mediane dentro gli intervalli, danni e PF
// che crescono con il GS (in generale, non a ogni gradino).
func TestStatisticheDelCatalogo(t *testing.T) {
	mostri := mostriDelSeed(t)
	stat := calcolaStatistiche(mostri, "")
	if len(stat) < 25 {
		t.Fatalf("GS con statistiche: %d", len(stat))
	}
	for _, s := range stat {
		for nome, i := range map[string]Intervallo{"CA": s.ClasseArmatura, "PF": s.PuntiFerita, "danni": s.DanniARound} {
			if i.Mediana < i.Minimo || i.Mediana > i.Massimo {
				t.Errorf("GS %g, %s: mediana %g fuori da %g–%g", s.GradoSfida, nome, i.Mediana, i.Minimo, i.Massimo)
			}
		}
		if s.NumeroMostri == 0 {
			t.Errorf("GS %g senza mostri", s.GradoSfida)
		}
	}
	trova := func(g float64) StatisticaGS {
		for _, s := range stat {
			if s.GradoSfida == g {
				return s
			}
		}
		t.Fatalf("manca il GS %g", g)
		return StatisticaGS{}
	}
	if !(trova(1).PuntiFerita.Mediana < trova(10).PuntiFerita.Mediana && trova(10).PuntiFerita.Mediana < trova(20).PuntiFerita.Mediana) {
		t.Errorf("PF che non crescono con il GS: %g, %g, %g", trova(1).PuntiFerita.Mediana, trova(10).PuntiFerita.Mediana, trova(20).PuntiFerita.Mediana)
	}
	if !(trova(1).DanniARound.Mediana < trova(10).DanniARound.Mediana && trova(10).DanniARound.Mediana < trova(20).DanniARound.Mediana) {
		t.Errorf("danni che non crescono con il GS: %g, %g, %g", trova(1).DanniARound.Mediana, trova(10).DanniARound.Mediana, trova(20).DanniARound.Mediana)
	}
	// per tipo: solo i draghi
	draghi := calcolaStatistiche(mostri, "Drago")
	if len(draghi) == 0 || *draghi[0].TipoCreatura != "Drago" {
		t.Errorf("statistiche dei draghi: %d", len(draghi))
	}
	t.Logf("GS 5: CA %v, PF %v, danni %v, bonus %v, CD %v, tratti %d (es. %s)", trova(5).ClasseArmatura, trova(5).PuntiFerita, trova(5).DanniARound,
		trova(5).BonusAttacco, trova(5).ClasseDifficolta, len(trova(5).Tratti), func() string {
			if len(trova(5).Tratti) > 0 {
				return trova(5).Tratti[0].Nome
			}
			return ""
		}())
}

// Taratura: su tutti i mostri dell'SRD con un GS, quanto la stima si discosta
// dal GS vero (in gradini della scala dei GS). È un risultato da riportare;
// il test chiede solo che la stima non sia casuale.
func TestTaraturaStimaGS(t *testing.T) {
	mostri := mostriDelSeed(t)
	rif := calcolaStatistiche(mostri, "")
	var scarti []float64
	entro1, entro2 := 0, 0
	peggiori := []string{}
	for _, m := range mostri {
		if m.GradoSfida == nil || m.PuntiFerita == nil {
			continue
		}
		s, err := stimaConRiferimento(m, rif)
		if err != nil {
			t.Fatal(err)
		}
		d := math.Abs(*s.Scarto)
		scarti = append(scarti, d)
		if d <= 1 {
			entro1++
		}
		if d <= 2 {
			entro2++
		}
		if d >= 6 {
			peggiori = append(peggiori, m.Nome)
		}
	}
	n := float64(len(scarti))
	somma := 0.0
	for _, d := range scarti {
		somma += d
	}
	sort.Float64s(scarti)
	t.Logf("taratura su %d mostri: scarto medio %.2f gradini, mediano %.0f; entro 1 gradino %.0f%%, entro 2 %.0f%%; scarti di 6+ gradini: %d (%s)",
		len(scarti), somma/n, scarti[len(scarti)/2], float64(entro1)/n*100, float64(entro2)/n*100, len(peggiori), strings.Join(peggiori, ", "))
	if float64(entro2)/n < 0.5 {
		t.Errorf("la stima è troppo lontana dal GS vero: solo il %.0f%% entro 2 gradini", float64(entro2)/n*100)
	}
}
