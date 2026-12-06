package condizioni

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

func (s *service) GetAll(ctx context.Context, filtri FiltriBG) (*ListaCondizioni, error) {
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

    return &ListaCondizioni{
        Pagina:           pagina,
        NumeroDiElementi: totale,
        Condizioni:         lista,
    }, nil
}

func (s *service) GetByID(ctx context.Context, id string) (*Condizione, error) {
    if id == "" {
        return nil, ErrCondizioneIDMissing
    }

    m, err := s.repo.FindByID(ctx, id)
    if err != nil {
        return nil, fmt.Errorf("service.GetByID: %w", err)
    }
    if m == nil {
        return nil, ErrCondizioneNotFound
    }

    return m, nil
}