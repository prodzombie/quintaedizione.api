package transports

import (
	"encoding/json"
	"net/http"
	"strconv"

	"quintaedizione.api/internal/oggetti"

	"github.com/gorilla/mux"
)

// OggettiHTTPHandler gestisce le richieste HTTP per il dominio oggetti.
type OggettiHTTPHandler struct {
	service oggetti.Service
}

// NewOggettiHTTPHandler crea un nuovo handler HTTP per gli oggetti.
func NewOggettiHTTPHandler(service oggetti.Service) *OggettiHTTPHandler {
	return &OggettiHTTPHandler{
		service: service,
	}
}

// RegisterRoutes registra gli endpoint nel router fornito.
func (h *OggettiHTTPHandler) RegisterRoutes(router *mux.Router) {
	router.HandleFunc("/oggetti", h.GetOggetti).Methods(http.MethodGet)
	router.HandleFunc("/oggetti/{id-oggetto}", h.GetOggettoByID).Methods(http.MethodGet)
}

// GetOggetti gestisce GET /oggetti.
func (h *OggettiHTTPHandler) GetOggetti(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	query := r.URL.Query()

	filters := oggetti.OggettiFilters{
		Limit:  20,
		Offset: 0,
	}

	// Parsing del filtro "nome"
	if nome := query.Get("nome"); nome != "" {
		filters.Nome = &nome
	}

	// Parsing del filtro "tipo"
	if tipoStr := query.Get("tipo"); tipoStr != "" {
		tipo := oggetti.TipoOggetto(tipoStr)
		filters.Tipo = &tipo
	}

	// Parsing del filtro "documentazione-di-riferimento"
	if docRif := query.Get("documentazione-di-riferimento"); docRif != "" {
		filters.DocumentazioneDiRiferimento = &docRif
	}

	// Parsing del sort
	if sort := query.Get("sort"); sort != "" {
		filters.Sort = &sort
	}

	// Parsing di $limit
	if limitStr := query.Get("$limit"); limitStr != "" {
		limit, err := strconv.Atoi(limitStr)
		if err != nil {
			writeError(w, oggetti.ErrBadRequest("$limit deve essere un numero intero"))
			return
		}
		filters.Limit = limit
	}

	// Parsing di $offset
	if offsetStr := query.Get("$offset"); offsetStr != "" {
		offset, err := strconv.Atoi(offsetStr)
		if err != nil {
			writeError(w, oggetti.ErrBadRequest("$offset deve essere un numero intero"))
			return
		}
		filters.Offset = offset
	}

	risultati, totale, err := h.service.GetOggetti(ctx, filters)
	if err != nil {
		writeError(w, err)
		return
	}

	response := oggetti.NewOggettiListResponse(risultati, totale, filters.Limit, filters.Offset)
	writeJSON(w, http.StatusOK, response)
}

// GetOggettoByID gestisce GET /oggetti/{id-oggetto}.
func (h *OggettiHTTPHandler) GetOggettoByID(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	vars := mux.Vars(r)
	id := vars["id-oggetto"]

	result, err := h.service.GetOggettoByID(ctx, id)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, result)
}

// ---------------------------------------------------------------------------
// Funzioni helper di risposta
// ---------------------------------------------------------------------------

// writeJSON scrive una risposta JSON con lo status code indicato.
func writeJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		http.Error(w, "errore nella serializzazione JSON", http.StatusInternalServerError)
	}
}

// writeError scrive una risposta di errore, mappando DomainError al codice
// HTTP appropriato.
func writeError(w http.ResponseWriter, err error) {
	if de, ok := oggetti.IsDomainError(err); ok {
		writeJSON(w, de.Code, de)
		return
	}
	writeJSON(w, http.StatusInternalServerError, map[string]string{
		"tipo":      "ERRORE_INTERNO",
		"messaggio": "errore interno del server",
	})
}
