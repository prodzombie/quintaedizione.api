package transports_test

import (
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

func TestGetOggetti_InvalidLimit(t *testing.T) {
	mockSvc := new(MockService)
	handler := transports.NewOggettiHTTPHandler(mockSvc)

	router := mux.NewRouter()
	handler.RegisterRoutes(router)

	req := httptest.NewRequest(http.MethodGet, "/oggetti?$limit=abc", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var errResp oggetti.DomainError
	err := json.NewDecoder(w.Body).Decode(&errResp)
	assert.NoError(t, err)
	assert.Equal(t, "RICHIESTA_NON_VALIDA", errResp.Type)
}

func TestGetOggetti_InvalidOffset(t *testing.T) {
	mockSvc := new(MockService)
	handler := transports.NewOggettiHTTPHandler(mockSvc)

	router := mux.NewRouter()
	handler.RegisterRoutes(router)

	req := httptest.NewRequest(http.MethodGet, "/oggetti?$offset=xyz", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestGetOggetti_InvalidTipo(t *testing.T) {
	mockSvc := new(MockService)
	handler := transports.NewOggettiHTTPHandler(mockSvc)

	tipoInvalido := oggetti.TipoOggetto("TipoInventato")
	mockSvc.On("GetOggetti", mock.Anything, mock.MatchedBy(func(f oggetti.OggettiFilters) bool {
		return f.Tipo != nil && *f.Tipo == tipoInvalido
	})).Return([]oggetti.Oggetto(nil), 0, oggetti.ErrBadRequest("tipo oggetto non valido"))

	router := mux.NewRouter()
	handler.RegisterRoutes(router)

	req := httptest.NewRequest(http.MethodGet, "/oggetti?tipo=TipoInventato", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestGetOggetti_EmptyResult(t *testing.T) {
	mockSvc := new(MockService)
	handler := transports.NewOggettiHTTPHandler(mockSvc)

	mockSvc.On("GetOggetti", mock.Anything, mock.AnythingOfType("oggetti.OggettiFilters")).
		Return([]oggetti.Oggetto{}, 0, nil)

	router := mux.NewRouter()
	handler.RegisterRoutes(router)

	req := httptest.NewRequest(http.MethodGet, "/oggetti?nome=inesistente", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response oggetti.OggettiListResponse
	err := json.NewDecoder(w.Body).Decode(&response)
	assert.NoError(t, err)
	assert.Equal(t, 0, response.NumeroDiElementi)
	assert.Empty(t, response.Oggetti)
}
