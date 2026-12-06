package classi

import (
	"context"
	"fmt"
)

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

// ---------------------------------------------------------------------------
// Classi
// ---------------------------------------------------------------------------

func (s *service) GetAll(ctx context.Context, filtri FiltriClassi) (*ListaClassi, error) {
	if filtri.Limit <= 0 {
		filtri.Limit = 20
	}

	lista, totale, err := s.repo.FindAll(ctx, filtri)
	if err != nil {
		return nil, fmt.Errorf("service.GetAll: %w", err)
	}

	pagina := 0
	if filtri.Limit > 0 {
		pagina = filtri.Offset / filtri.Limit
	}

	return &ListaClassi{
		Pagina:           pagina,
		NumeroDiElementi: totale,
		Classi:           lista,
	}, nil
}

func (s *service) GetByID(ctx context.Context, id string) (*Classe, error) {
	if id == "" {
		return nil, ErrClasseIDMissing
	}

	c, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("service.GetByID: %w", err)
	}
	if c == nil {
		return nil, ErrClasseNotFound
	}

	return c, nil
}

// ---------------------------------------------------------------------------
// Sottoclassi (annidate)
// ---------------------------------------------------------------------------

func (s *service) GetSottoclassiByClasse(ctx context.Context, idClasse string, filtri FiltriSottoclassi) (*ListaSottoclassi, error) {
	if idClasse == "" {
		return nil, ErrClasseIDMissing
	}

	if filtri.Limit <= 0 {
		filtri.Limit = 20
	}

	// Verifica che la classe esista
	classe, err := s.repo.FindByID(ctx, idClasse)
	if err != nil {
		return nil, fmt.Errorf("service.GetSottoclassiByClasse: %w", err)
	}
	if classe == nil {
		return nil, ErrClasseNotFound
	}

	lista, totale, err := s.repo.FindSottoclassiByClasse(ctx, idClasse, filtri)
	if err != nil {
		return nil, fmt.Errorf("service.GetSottoclassiByClasse: %w", err)
	}

	pagina := 0
	if filtri.Limit > 0 {
		pagina = filtri.Offset / filtri.Limit
	}

	return &ListaSottoclassi{
		Pagina:           pagina,
		NumeroDiElementi: totale,
		Sottoclassi:      lista,
	}, nil
}

func (s *service) GetSottoclasseByID(ctx context.Context, idClasse string, idSottoclasse string) (*SottoClasse, error) {
	if idClasse == "" {
		return nil, ErrClasseIDMissing
	}
	if idSottoclasse == "" {
		return nil, ErrSottoclasseIDMissing
	}

	// Verifica che la classe esista
	classe, err := s.repo.FindByID(ctx, idClasse)
	if err != nil {
		return nil, fmt.Errorf("service.GetSottoclasseByID: %w", err)
	}
	if classe == nil {
		return nil, ErrClasseNotFound
	}

	sc, err := s.repo.FindSottoclasseByID(ctx, idClasse, idSottoclasse)
	if err != nil {
		return nil, fmt.Errorf("service.GetSottoclasseByID: %w", err)
	}
	if sc == nil {
		return nil, ErrSottoclasseNotFound
	}

	return sc, nil
}

func (s *service) GetSottoclassiByID(ctx context.Context, idSottoclasse string) (*SottoClasse, error) {

	if idSottoclasse == "" {
		return nil, ErrSottoclasseIDMissing
	}

	sc, err := s.repo.FindSottoclassiByID(ctx, idSottoclasse)
	if err != nil {
		return nil, fmt.Errorf("service.GetSottoclassiByID: %w", err)
	}
	if sc == nil {
		return nil, ErrSottoclasseNotFound
	}

	return sc, nil
}
