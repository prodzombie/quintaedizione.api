package ricerca

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"
)

const (
	limiteSuggerimentiDefault = 10
	limiteSuggerimentiMax     = 50
)

// Suggerisci valida i parametri della ricerca per nome multi-dominio e
// delega al repository. tipi vuoto = tutti i tipi.
func (s *service) Suggerisci(ctx context.Context, q string, tipi []string, limit int) (RispostaSuggerimenti, error) {
	q = strings.TrimSpace(q)
	if utf8.RuneCountInString(q) < 2 {
		return RispostaSuggerimenti{}, ErrQueryTroppoCorta
	}
	if limit <= 0 {
		limit = limiteSuggerimentiDefault
	}
	if limit > limiteSuggerimentiMax {
		limit = limiteSuggerimentiMax
	}
	var scelti []TipoRicerca
	for _, t := range tipi {
		t = strings.ToUpper(strings.TrimSpace(t))
		if t == "" {
			continue
		}
		if !TipiValidi[TipoRicerca(t)] {
			return RispostaSuggerimenti{}, ErrTipoNonValido
		}
		scelti = append(scelti, TipoRicerca(t))
	}
	if len(scelti) == 0 {
		scelti = OrdineTipi
	}
	sugg, err := s.repo.Suggerisci(ctx, q, scelti, limit)
	if err != nil {
		return RispostaSuggerimenti{}, fmt.Errorf("service.Suggerisci: %w", err)
	}
	if sugg == nil {
		sugg = []Suggerimento{}
	}
	return RispostaSuggerimenti{Query: q, Suggerimenti: sugg}, nil
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) Ricerca(ctx context.Context, req ContestoRicerca) (RisultatoRicerca, error) {
	// Validazione
	if err := ValidaContesto(req); err != nil {
		return nil, err
	}

	// Default condizione
	if req.Condizione == nil {
		and := "and"
		req.Condizione = &and
	}

	// Default limit
	if req.Limit == nil {
		all := -1
		req.Limit = &all
	}

	// Default offset
	if req.Offset == nil {
		zero := 0
		req.Offset = &zero
	}

	risultato := make(RisultatoRicerca)

	// Esegui ricerca per ogni tipo richiesto
	for _, tipoStr := range req.Tipi {
		tipo := TipoRicerca(tipoStr)

		records, totale, err := s.repo.Cerca(ctx, tipo, req)
		if err != nil {
			return nil, fmt.Errorf("service.Ricerca [%s]: %w", tipo, err)
		}

		// Applica field projection
		var risultati []map[string]interface{}
		for _, record := range records {
			projected := ApplicaProjection(record, req.CampiInRisposta)
			risultati = append(risultati, projected)
		}

		if risultati == nil {
			risultati = []map[string]interface{}{}
		}

		risultato[string(tipo)] = RisultatoPerTipo{
			Totale:    totale,
			Risultati: risultati,
		}
	}

	return risultato, nil
}