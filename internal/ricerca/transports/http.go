package transports

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
	"quintaedizione.api/internal/ricerca"
)

type RicercaHTTPHandler struct {
	svc ricerca.Service
}

func NewRicercaHTTPHandler(svc ricerca.Service) *RicercaHTTPHandler {
	return &RicercaHTTPHandler{svc: svc}
}

func (h *RicercaHTTPHandler) RegisterRoutes(router *mux.Router) {
	// POST /ricerca come da swagger
	router.HandleFunc("/ricerca", h.Ricerca).Methods(http.MethodPost)
	// GET /ricerca/suggerimenti: ricerca per nome su tutti i domini, per i
	// suggerimenti mentre si digita
	router.HandleFunc("/ricerca/suggerimenti", h.Suggerimenti).Methods(http.MethodGet)
}

// ---------------------------------------------------------------------------
// GET /ricerca/suggerimenti?q=...&tipi=MOSTRI,INCANTESIMI&$limit=10
// ---------------------------------------------------------------------------

func (h *RicercaHTTPHandler) Suggerimenti(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit := 0
	if l := q.Get("$limit"); l != "" {
		n, err := strconv.Atoi(l)
		if err != nil {
			writeError(w, http.StatusBadRequest, "$limit deve essere un numero intero")
			return
		}
		limit = n
	}
	var tipi []string
	for _, v := range q["tipi"] {
		tipi = append(tipi, strings.Split(v, ",")...)
	}
	risposta, err := h.svc.Suggerisci(r.Context(), q.Get("q"), tipi, limit)
	if err != nil {
		switch {
		case errors.Is(err, ricerca.ErrQueryTroppoCorta), errors.Is(err, ricerca.ErrTipoNonValido):
			writeError(w, http.StatusBadRequest, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}
	writeJSON(w, http.StatusOK, risposta)
}

// ---------------------------------------------------------------------------
// POST /ricerca
// ---------------------------------------------------------------------------

func (h *RicercaHTTPHandler) Ricerca(w http.ResponseWriter, r *http.Request) {
	var req ricerca.ContestoRicerca

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "body non valido: "+err.Error())
		return
	}

	risultato, err := h.svc.Ricerca(r.Context(), req)
	if err != nil {
		switch {
		case errors.Is(err, ricerca.ErrTipiMancanti):
			writeError(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, ricerca.ErrTipoNonValido):
			writeError(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, ricerca.ErrCondizioneNonValida):
			writeError(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, ricerca.ErrSortNonValido):
			writeError(w, http.StatusBadRequest, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	writeJSON(w, http.StatusOK, risultato)
}

// ---------------------------------------------------------------------------
// Helper
// ---------------------------------------------------------------------------

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"errore": msg})
}