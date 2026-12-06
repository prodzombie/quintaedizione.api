package transports_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"quintaedizione.api/internal/oggetti"
	"quintaedizione.api/internal/oggetti/transports"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockService è un mock dell'interfaccia oggetti.Service.
type MockService struct {
	mock.Mock
}

func (m *MockService) GetOggetti(ctx context.Context, filters oggetti.OggettiFilters) ([]oggetti.Oggetto, int, error) {
	args := m.Called(ctx, filters)
	return args.Get(0).([]oggetti.Oggetto), args.Int(1), args.Error(2)
}

func (m *MockService) GetOggettoByID(ctx context.Context, id string) (*oggetti.Oggetto, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*oggetti.Oggetto), args.Error(1)
}

func TestGetOggetti_Success(t *testing.T) {
	mockSvc := new(MockService)
	handler := transports.NewOggettiHTTPHandler(mockSvc)

	oggettiResult := []oggetti.Oggetto{
		{ID: "spada-lunga", Nome: "Spada Lunga", TipoOggetto: oggetti.TipoOggettoArma},
	}

	mockSvc.On("GetOggetti", mock.Anything, mock.AnythingOfType("oggetti.OggettiFilters")).
		Return(oggettiResult, 1, nil)

	router := mux.NewRouter()
	handler.RegisterRoutes(router)

	req := httptest.NewRequest(http.MethodGet, "/oggetti?nome=spada", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response oggetti.OggettiListResponse
	err := json.NewDecoder(w.Body).Decode(&response)
	assert.NoError(t, err)
	assert.Equal(t, 1, response.NumeroDiElementi)
	assert.Len(t, response.Oggetti, 1)
	assert.Equal(t, "Spada Lunga", response.Oggetti[0].Nome)
}

func TestGetOggettoByID_NotFound(t *testing.T) {
	mockSvc := new(MockService)
	handler := transports.NewOggettiHTTPHandler(mockSvc)

	mockSvc.On("GetOggettoByID", mock.Anything, "id-inesistente").
		Return(nil, oggetti.ErrOggettoNotFound("id-inesistente"))

	router := mux.NewRouter()
	handler.RegisterRoutes(router)

	req := httptest.NewRequest(http.MethodGet, "/oggetti/id-inesistente", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestGetOggettoByID_Success(t *testing.T) {
	mockSvc := new(MockService)
	handler := transports.NewOggettiHTTPHandler(mockSvc)

	expected := &oggetti.Oggetto{
		ID:          "cotta-di-maglia",
		Nome:        "Cotta di Maglia",
		TipoOggetto: oggetti.TipoOggettoArmatura,
		Rarita:      oggetti.RaritaNessuna,
		Quantita:    1,
	}

	mockSvc.On("GetOggettoByID", mock.Anything, "cotta-di-maglia").
		Return(expected, nil)

	router := mux.NewRouter()
	handler.RegisterRoutes(router)

	req := httptest.NewRequest(http.MethodGet, "/oggetti/cotta-di-maglia", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var result oggetti.Oggetto
	err := json.NewDecoder(w.Body).Decode(&result)
	assert.NoError(t, err)
	assert.Equal(t, "Cotta di Maglia", result.Nome)
}
