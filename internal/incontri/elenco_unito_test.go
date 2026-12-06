package incontri

import (
	"context"
	"errors"
	"testing"
)

// catalogoFinto restituisce l'elenco già ordinato, con la paginazione chiesta.
type catalogoFinto struct {
	repoFinto
	mostri []MostroElenco
}

func (r catalogoFinto) ElencoMostri(_ context.Context, f FiltriMostri) ([]MostroElenco, int, error) {
	tenuti := filtraMostri(r.mostri, f)
	ordinaMostri(tenuti)
	return paginaMostri(tenuti, f), len(tenuti), nil
}

type utentiFinti []MostroElenco

func (u utentiFinti) PEMostro(context.Context, string) (*MostroPE, error) { return nil, nil }
func (u utentiFinti) Elenco(context.Context) ([]MostroElenco, error)      { return u, nil }

func TestElencoMostri_FonteTutti(t *testing.T) {
	catalogo := catalogoFinto{mostri: []MostroElenco{
		{ID: "a", Nome: "Aboleth", PE: pe(5900)},
		{ID: "g", Nome: "Goblin", PE: pe(50)},
		{ID: "o", Nome: "Orco", PE: pe(100)},
	}}
	svc := NewService(catalogo)
	CollegaMostriUtente(svc, utentiFinti{
		{ID: "cu-1", Nome: "Bestia mia", PE: pe(200)},
		{ID: "cu-2", Nome: "Senza PE"},
	})
	ids := func(r RispostaElencoMostri) []string {
		var out []string
		for _, m := range r.Mostri {
			out = append(out, m.ID)
		}
		return out
	}
	casi := []struct {
		f      FiltriMostri
		attesi []string
		totale int
	}{
		{FiltriMostri{Fonte: FonteTutti}, []string{"a", "cu-1", "o", "g", "cu-2"}, 5},
		// la pagina si prende sull'elenco unito
		{FiltriMostri{Fonte: FonteTutti, Limit: 2, Offset: 1}, []string{"cu-1", "o"}, 5},
		{FiltriMostri{Fonte: FonteTutti, PEMassimo: pe(150)}, []string{"o", "g"}, 2},
		{FiltriMostri{Fonte: FonteTutti, Nome: "bestia"}, []string{"cu-1"}, 1},
		{FiltriMostri{}, []string{"a", "o", "g"}, 3},
		{FiltriMostri{Fonte: FonteUtenti}, []string{"cu-1", "cu-2"}, 2},
	}
	for _, c := range casi {
		r, err := svc.ElencoMostri(context.Background(), c.f)
		if err != nil {
			t.Fatalf("%+v: %v", c.f, err)
		}
		if got := ids(r); len(got) != len(c.attesi) || r.NumeroDiElementi != c.totale {
			t.Errorf("%+v: %v (totale %d), attesi %v (totale %d)", c.f, got, r.NumeroDiElementi, c.attesi, c.totale)
		} else {
			for i := range got {
				if got[i] != c.attesi[i] {
					t.Errorf("%+v: %v, attesi %v", c.f, got, c.attesi)
					break
				}
			}
		}
	}
	if _, err := svc.ElencoMostri(context.Background(), FiltriMostri{Fonte: "altro"}); err == nil {
		t.Error("fonte non valida accettata")
	}
}

func TestCalcola_OmettiNonTrovati(t *testing.T) {
	svc := NewService(repoFinto{mostri: map[string]MostroPE{"goblin": {ID: "goblin", Nome: "Goblin", PE: pe(50)}}})
	req := RichiestaCalcolo{Livelli: []int{1}, Mostri: []MostroRichiesto{{IDMostro: "sparito", Quantita: 1}, {IDMostro: "goblin", Quantita: 2}}}
	var errMostro *ErrMostroNonTrovato
	if _, err := svc.Calcola(context.Background(), req); !errors.As(err, &errMostro) {
		t.Fatalf("senza ometti-non-trovati: atteso mostro non trovato, ricevuto %v", err)
	}
	req.OmettiNonTrovati = true
	r, err := svc.Calcola(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.MostriNonTrovati) != 1 || r.MostriNonTrovati[0] != "sparito" || len(r.Mostri) != 1 || r.PETotali != 100 {
		t.Errorf("risposta inattesa: %+v", r)
	}
	// se non resta nessun mostro, la difficoltà non c'è
	req.Mostri = req.Mostri[:1]
	if r, err = svc.Calcola(context.Background(), req); err != nil || r.Difficolta != nil {
		t.Errorf("solo mostri spariti: difficoltà %v, errore %v", r.Difficolta, err)
	}
}
