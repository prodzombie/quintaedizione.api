package incontri

import (
	"context"
	"errors"
	"testing"
)

// tabella "Budget di PE per personaggio" dell'SRD (solo i livelli usati)
var tabellaTest = []BudgetLivello{
	{Livello: 1, Facile: 50, Media: 75, Difficile: 100},
	{Livello: 3, Facile: 150, Media: 225, Difficile: 400},
	{Livello: 5, Facile: 500, Media: 750, Difficile: 1100},
	{Livello: 15, Facile: 3300, Media: 5400, Difficile: 7800},
}

type repoFinto struct{ mostri map[string]MostroPE }

func (r repoFinto) BudgetPE(context.Context) ([]BudgetLivello, error) { return tabellaTest, nil }

func (r repoFinto) PEMostri(_ context.Context, ids []string) (map[string]MostroPE, error) {
	out := map[string]MostroPE{}
	for _, id := range ids {
		if m, ok := r.mostri[id]; ok {
			out[id] = m
		}
	}
	return out, nil
}

func (r repoFinto) ElencoMostri(context.Context, FiltriMostri) ([]MostroElenco, int, error) {
	return nil, 0, nil
}

func pe(n int) *int { return &n }

func ripeti(livello, n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = livello
	}
	return out
}

var mostriTest = map[string]MostroPE{
	"guerriero-bugbear":  {ID: "guerriero-bugbear", Nome: "Guerriero bugbear", GradoSfida: 1, PE: pe(200)},
	"topo-gigante":       {ID: "topo-gigante", Nome: "Topo gigante", GradoSfida: 0.125, PE: pe(25)},
	"druido":             {ID: "druido", Nome: "Druido", GradoSfida: 2, PE: pe(450)},
	"uccello-stigeo":     {ID: "uccello-stigeo", Nome: "Uccello stigeo", GradoSfida: 0.125, PE: pe(25)},
	"drago-rosso-adulto": {ID: "drago-rosso-adulto", Nome: "Drago rosso adulto", GradoSfida: 17, PE: pe(18000), PETana: pe(20000)},
	"gigante-del-fuoco":  {ID: "gigante-del-fuoco", Nome: "Gigante del fuoco", GradoSfida: 9, PE: pe(5000)},
	"oggetto-animato":    {ID: "oggetto-animato", Nome: "Oggetto animato"},
}

// I tre esempi della sezione "Fase 3: Spendere il budget" dell'SRD.
func TestCalcola_EsempiSRD(t *testing.T) {
	svc := NewService(repoFinto{mostri: mostriTest})
	casi := []struct {
		nome       string
		livelli    []int
		mostri     []MostroRichiesto
		budget     int // della difficoltà dell'esempio
		quale      string
		peTotali   int
		difficolta string
	}{
		{"esempio 1: facile, quattro personaggi al 1º livello, 1 guerriero bugbear",
			ripeti(1, 4), []MostroRichiesto{{IDMostro: "guerriero-bugbear", Quantita: 1}},
			200, DifficoltaFacile, 200, DifficoltaFacile},
		{"esempio 1: 6 topi giganti",
			ripeti(1, 4), []MostroRichiesto{{IDMostro: "topo-gigante", Quantita: 6}},
			200, DifficoltaFacile, 150, DifficoltaFacile},
		{"esempio 2: media, cinque personaggi al 3º livello, 2 druidi e 9 uccelli stigei",
			ripeti(3, 5), []MostroRichiesto{{IDMostro: "druido", Quantita: 2}, {IDMostro: "uccello-stigeo", Quantita: 9}},
			1125, DifficoltaMedia, 1125, DifficoltaMedia},
		{"esempio 3: difficile, sei personaggi al 15º livello, 2 draghi rossi adulti e 2 giganti del fuoco",
			ripeti(15, 6), []MostroRichiesto{{IDMostro: "drago-rosso-adulto", Quantita: 2}, {IDMostro: "gigante-del-fuoco", Quantita: 2}},
			46800, DifficoltaDifficile, 46000, DifficoltaDifficile},
	}
	for _, c := range casi {
		r, err := svc.Calcola(context.Background(), RichiestaCalcolo{Livelli: c.livelli, Mostri: c.mostri})
		if err != nil {
			t.Fatalf("%s: %v", c.nome, err)
		}
		budget := map[string]int{DifficoltaFacile: r.Budget.Facile, DifficoltaMedia: r.Budget.Media, DifficoltaDifficile: r.Budget.Difficile}[c.quale]
		if budget != c.budget {
			t.Errorf("%s: budget %s = %d, atteso %d", c.nome, c.quale, budget, c.budget)
		}
		if r.PETotali != c.peTotali {
			t.Errorf("%s: PE totali = %d, attesi %d", c.nome, r.PETotali, c.peTotali)
		}
		if r.Difficolta == nil || *r.Difficolta != c.difficolta {
			t.Errorf("%s: difficoltà = %v, attesa %s", c.nome, r.Difficolta, c.difficolta)
		}
	}
}

func TestCalcola_LivelliMisti(t *testing.T) {
	svc := NewService(repoFinto{mostri: mostriTest})
	r, err := svc.Calcola(context.Background(), RichiestaCalcolo{Livelli: []int{3, 3, 5}})
	if err != nil {
		t.Fatal(err)
	}
	// somma per personaggio: 225 + 225 + 750
	if r.Budget != (Budget{Facile: 800, Media: 1200, Difficile: 1900}) {
		t.Errorf("budget = %+v", r.Budget)
	}
	if r.Difficolta != nil || r.PETotali != 0 || r.Residuo != r.Budget || r.NumeroPersonaggi != 3 {
		t.Errorf("senza mostri: difficoltà %v, PE %d, residuo %+v", r.Difficolta, r.PETotali, r.Residuo)
	}
}

func TestCalcola_DifficoltaEResiduo(t *testing.T) {
	svc := NewService(repoFinto{mostri: mostriTest})
	calcola := func(mostri ...MostroRichiesto) RispostaCalcolo {
		r, err := svc.Calcola(context.Background(), RichiestaCalcolo{Livelli: ripeti(1, 4), Mostri: mostri})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	// budget 200 / 300 / 400
	if r := calcola(MostroRichiesto{IDMostro: "topo-gigante", Quantita: 9}); *r.Difficolta != DifficoltaMedia || r.Residuo.Facile != -25 {
		t.Errorf("225 PE: %s, residuo facile %d", *r.Difficolta, r.Residuo.Facile)
	}
	if r := calcola(MostroRichiesto{IDMostro: "druido", Quantita: 1}); *r.Difficolta != DifficoltaMortale || r.Residuo.Difficile != -50 {
		t.Errorf("450 PE: %s, residuo difficile %d", *r.Difficolta, r.Residuo.Difficile)
	}
	// PE "nella tana" solo se richiesti e presenti
	if r := calcola(MostroRichiesto{IDMostro: "drago-rosso-adulto", Quantita: 1, NellaTana: true}); r.Mostri[0].PE != 20000 || !r.Mostri[0].NellaTana {
		t.Errorf("nella tana: %+v", r.Mostri[0])
	}
	if r := calcola(MostroRichiesto{IDMostro: "druido", Quantita: 1, NellaTana: true}); r.Mostri[0].PE != 450 || r.Mostri[0].NellaTana {
		t.Errorf("senza PE di tana: %+v", r.Mostri[0])
	}
}

func TestCalcola_Errori(t *testing.T) {
	svc := NewService(repoFinto{mostri: mostriTest})
	richieste := map[string]RichiestaCalcolo{
		"livelli mancanti":   {},
		"livello 0":          {Livelli: []int{0}},
		"livello 21":         {Livelli: []int{21}},
		"quantità 0":         {Livelli: []int{1}, Mostri: []MostroRichiesto{{IDMostro: "druido"}}},
		"mostro senza PE":    {Livelli: []int{1}, Mostri: []MostroRichiesto{{IDMostro: "oggetto-animato", Quantita: 1}}},
		"troppi personaggi":  {Livelli: ripeti(1, MaxPersonaggi+1)},
		"id-mostro mancante": {Livelli: []int{1}, Mostri: []MostroRichiesto{{Quantita: 1}}},
	}
	for nome, req := range richieste {
		_, err := svc.Calcola(context.Background(), req)
		var e *ErrRichiesta
		if !errors.As(err, &e) {
			t.Errorf("%s: errore = %v, atteso ErrRichiesta", nome, err)
		}
	}
	_, err := svc.Calcola(context.Background(), RichiestaCalcolo{Livelli: []int{1}, Mostri: []MostroRichiesto{{IDMostro: "inesistente", Quantita: 1}}})
	var nf *ErrMostroNonTrovato
	if !errors.As(err, &nf) {
		t.Errorf("mostro inesistente: errore = %v", err)
	}
	// livello valido ma assente dalla tabella: errore del server, non della richiesta
	if _, err := svc.Calcola(context.Background(), RichiestaCalcolo{Livelli: []int{2}}); !errors.Is(err, ErrBudgetNonDisponibile) {
		t.Errorf("livello assente dalla tabella: errore = %v", err)
	}
}
