package oggetti_test

import (
	"context"

	"quintaedizione.api/internal/oggetti"

	"github.com/stretchr/testify/mock"
)

// MockRepository è il mock dell'interfaccia oggetti.Repository.
type MockRepository struct {
	mock.Mock
}

// GetOggetti mock.
func (m *MockRepository) GetOggetti(ctx context.Context, filters oggetti.OggettiFilters) ([]oggetti.Oggetto, int, error) {
	args := m.Called(ctx, filters)
	return args.Get(0).([]oggetti.Oggetto), args.Int(1), args.Error(2)
}

// GetOggettoByID mock.
func (m *MockRepository) GetOggettoByID(ctx context.Context, id string) (*oggetti.Oggetto, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*oggetti.Oggetto), args.Error(1)
}
