package oggetti_test

import (
	"context"
	"testing"

	"quintaedizione.api/internal/oggetti"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestService_GetOggetti_DefaultPagination(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := oggetti.NewService(mockRepo)
	ctx := context.Background()

	mockRepo.On("GetOggetti", ctx, mock.MatchedBy(func(f oggetti.OggettiFilters) bool {
		return f.Limit == 20 && f.Offset == 0
	})).Return([]oggetti.Oggetto{}, 0, nil)

	result, totale, err := svc.GetOggetti(ctx, oggetti.OggettiFilters{})
	assert.NoError(t, err)
	assert.Equal(t, 0, totale)
	assert.Empty(t, result)
}

func TestService_GetOggetti_LimitCap(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := oggetti.NewService(mockRepo)
	ctx := context.Background()

	mockRepo.On("GetOggetti", ctx, mock.MatchedBy(func(f oggetti.OggettiFilters) bool {
		return f.Limit == 100
	})).Return([]oggetti.Oggetto{}, 0, nil)

	_, _, err := svc.GetOggetti(ctx, oggetti.OggettiFilters{Limit: 500})
	assert.NoError(t, err)
}

func TestService_GetOggetti_InvalidTipo(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := oggetti.NewService(mockRepo)
	ctx := context.Background()

	tipoInvalido := oggetti.TipoOggetto("Inventato")
	_, _, err := svc.GetOggetti(ctx, oggetti.OggettiFilters{Tipo: &tipoInvalido})

	assert.Error(t, err)
	de, ok := oggetti.IsDomainError(err)
	assert.True(t, ok)
	assert.Equal(t, 400, de.Code)
}

func TestService_GetOggettoByID_EmptyID(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := oggetti.NewService(mockRepo)
	ctx := context.Background()

	_, err := svc.GetOggettoByID(ctx, "  ")
	assert.Error(t, err)
	de, ok := oggetti.IsDomainError(err)
	assert.True(t, ok)
	assert.Equal(t, 400, de.Code)
}

func TestService_GetOggettoByID_NotFound(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := oggetti.NewService(mockRepo)
	ctx := context.Background()

	mockRepo.On("GetOggettoByID", ctx, "id-inesistente").
		Return(nil, nil)

	_, err := svc.GetOggettoByID(ctx, "id-inesistente")
	assert.Error(t, err)
	de, ok := oggetti.IsDomainError(err)
	assert.True(t, ok)
	assert.Equal(t, 404, de.Code)
}

func TestService_GetOggettoByID_Success(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := oggetti.NewService(mockRepo)
	ctx := context.Background()

	expected := &oggetti.Oggetto{
		ID:          "spada-lunga",
		Nome:        "Spada Lunga",
		TipoOggetto: oggetti.TipoOggettoArma,
	}

	mockRepo.On("GetOggettoByID", ctx, "spada-lunga").
		Return(expected, nil)

	result, err := svc.GetOggettoByID(ctx, "spada-lunga")
	assert.NoError(t, err)
	assert.Equal(t, "Spada Lunga", result.Nome)
}

func TestService_GetOggetti_TrimNome(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := oggetti.NewService(mockRepo)
	ctx := context.Background()

	mockRepo.On("GetOggetti", ctx, mock.MatchedBy(func(f oggetti.OggettiFilters) bool {
		return f.Nome != nil && *f.Nome == "spada"
	})).Return([]oggetti.Oggetto{}, 0, nil)

	nome := "  spada  "
	_, _, err := svc.GetOggetti(ctx, oggetti.OggettiFilters{Nome: &nome})
	assert.NoError(t, err)
}

func TestService_GetOggetti_EmptyNomeBecomesNil(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := oggetti.NewService(mockRepo)
	ctx := context.Background()

	mockRepo.On("GetOggetti", ctx, mock.MatchedBy(func(f oggetti.OggettiFilters) bool {
		return f.Nome == nil
	})).Return([]oggetti.Oggetto{}, 0, nil)

	nome := "   "
	_, _, err := svc.GetOggetti(ctx, oggetti.OggettiFilters{Nome: &nome})
	assert.NoError(t, err)
}
