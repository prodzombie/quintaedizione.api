package transports

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
	"quintaedizione.api/internal/talenti"
)

type TalentiHTTPHandler struct {
	svc talenti.Service
}

func NewTalentiHTTPHandler(svc talenti.Service) *TalentiHTTPHandler {
	return &TalentiHTTPHandler{svc: svc}
}

func (h *TalentiHTTPHandler) RegisterRoutes(router *mux.Router) {
	router.HandleFunc("/talenti", h.GetAll).Methods(http.MethodGet)
	router.HandleFunc("/talenti/{id}", h.GetByID).Methods(http.MethodGet)
}

// ---------------------------------------------------------------------------
// GET /talenti
// ---------------------------------------------------------------------------

func (h *TalentiHTTPHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	filtri := talenti.FiltriTalenti{
		Limit:  20,
		Offset: 0,
	}

	if nome := q.Get("nome"); nome != "" {
		filtri.Nome = &nome
	}

	if cat := q.Get("categoria"); cat != "" {
		filtri.Categoria = &cat
	}

	if ripStr := q.Get("ripetibile"); ripStr != "" {
		rip := ripStr == "true"
		filtri.Ripetibile = &rip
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

	if lista.Talenti == nil {
		lista.Talenti = []talenti.Talento{}
	}

	writeJSON(w, http.StatusOK, lista)
}

// ---------------------------------------------------------------------------
// GET /talenti/{id}
// ---------------------------------------------------------------------------

func (h *TalentiHTTPHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := strings.TrimSpace(vars["id"])

	if id == "" {
		writeError(w, http.StatusBadRequest, "id talento mancante")
		return
	}

	t, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, talenti.ErrTalentoNotFound) {
			writeError(w, http.StatusNotFound, "talento non trovato")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, t)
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