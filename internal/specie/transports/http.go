package transports

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
	"quintaedizione.api/internal/specie"
)

type SpecieHTTPHandler struct {
	svc specie.Service
}

func NewSpecieHTTPHandler(svc specie.Service) *SpecieHTTPHandler {
	return &SpecieHTTPHandler{svc: svc}
}

func (h *SpecieHTTPHandler) RegisterRoutes(router *mux.Router) {
	router.HandleFunc("/specie", h.GetAll).Methods(http.MethodGet)
	router.HandleFunc("/specie/{id}", h.GetByID).Methods(http.MethodGet)
}

// ---------------------------------------------------------------------------
// GET /specie
// ---------------------------------------------------------------------------

func (h *SpecieHTTPHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	filtri := specie.FiltriSpecie{
		Limit:  20,
		Offset: 0,
	}

	if nome := q.Get("nome"); nome != "" {
		filtri.Nome = &nome
	}

	if taglia := q.Get("taglia"); taglia != "" {
		filtri.Taglia = &taglia
	}

	if tipo := q.Get("tipo"); tipo != "" {
		filtri.Tipo = &tipo
	}

	if docs := q["documentazione-di-riferimento"]; len(docs) > 0 {
		filtri.DocumentazioneRiferimento = docs
	}

	if sort := q.Get("sort"); sort == "asc" || sort == "desc" {
		filtri.Sort = &sort
	}

	if limitStr := q.Get("$limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			filtri.Limit = l
		}
	}

	if offsetStr := q.Get("$offset"); offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			filtri.Offset = o
		}
	}

	lista, err := h.svc.GetAll(r.Context(), filtri)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if lista.Specie == nil {
		lista.Specie = []specie.Specie{}
	}

	writeJSON(w, http.StatusOK, lista)
}

// ---------------------------------------------------------------------------
// GET /specie/{id}
// ---------------------------------------------------------------------------

func (h *SpecieHTTPHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := strings.TrimSpace(vars["id"])

	if id == "" {
		writeError(w, http.StatusBadRequest, "id specie mancante")
		return
	}

	sp, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, specie.ErrSpecieNotFound) {
			writeError(w, http.StatusNotFound, "specie non trovata")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, sp)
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