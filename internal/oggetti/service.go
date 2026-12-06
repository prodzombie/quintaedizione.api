package oggetti

import (
	"context"
	"strings"
)

// oggettiService è l'implementazione concreta dell'interfaccia Service.
type oggettiService struct {
	repo Repository
}

// NewService crea una nuova istanza del servizio oggetti.
func NewService(repo Repository) Service {
	return &oggettiService{
		repo: repo,
	}
}

// GetOggetti applica i valori di default ai filtri e delega al repository.
func (s *oggettiService) GetOggetti(ctx context.Context, filters OggettiFilters) ([]Oggetto, int, error) {
	// Valori di default per la paginazione
	if filters.Limit <= 0 {
		filters.Limit = 20
	}
	if filters.Limit > 100 {
		filters.Limit = 100
	}
	if filters.Offset < 0 {
		filters.Offset = 0
	}

	// Sanitizzazione del filtro nome
	if filters.Nome != nil {
		trimmed := strings.TrimSpace(*filters.Nome)
		if trimmed == "" {
			filters.Nome = nil
		} else {
			filters.Nome = &trimmed
		}
	}

	// Validazione del tipo oggetto se presente
	if filters.Tipo != nil && !filters.Tipo.IsValid() {
		return nil, 0, ErrBadRequest("tipo oggetto non valido")
	}

	return s.repo.GetOggetti(ctx, filters)
}

// GetOggettoByID valida l'ID e delega al repository.
func (s *oggettiService) GetOggettoByID(ctx context.Context, id string) (*Oggetto, error) {
	id = strings.TrimSpace(id)
	if id == "" {
		return nil, ErrBadRequest("id oggetto obbligatorio")
	}

	oggetto, err := s.repo.GetOggettoByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if oggetto == nil {
		return nil, ErrOggettoNotFound(id)
	}

	return oggetto, nil
}
