package incontri

import "context"

// Repository legge la tabella dei budget e i PE dei mostri.
type Repository interface {
	// BudgetPE restituisce la tabella ordinata per livello.
	BudgetPE(ctx context.Context) ([]BudgetLivello, error)
	// PEMostri restituisce i dati dei mostri indicati, per id; gli id
	// inesistenti sono assenti dalla mappa.
	PEMostri(ctx context.Context, ids []string) (map[string]MostroPE, error)
	// ElencoMostri restituisce una pagina dell'elenco leggero e il totale dei
	// mostri che corrispondono ai filtri.
	ElencoMostri(ctx context.Context, f FiltriMostri) ([]MostroElenco, int, error)
}

// Service espone la tabella e il calcolo della difficoltà.
type Service interface {
	BudgetPE(ctx context.Context) (RispostaBudget, error)
	Calcola(ctx context.Context, req RichiestaCalcolo) (RispostaCalcolo, error)
	ElencoMostri(ctx context.Context, f FiltriMostri) (RispostaElencoMostri, error)
}
