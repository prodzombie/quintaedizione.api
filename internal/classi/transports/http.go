package transports

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
	"quintaedizione.api/internal/classi"
)

type ClassiHTTPHandler struct {
	svc classi.Service
}

func NewClassiHTTPHandler(svc classi.Service) *ClassiHTTPHandler {
	return &ClassiHTTPHandler{svc: svc}
}

func (h *ClassiHTTPHandler) RegisterRoutes(router *mux.Router) {
	// ✅ Route classi
	router.HandleFunc("/classi", h.GetAll).Methods(http.MethodGet)
	router.HandleFunc("/classi/{id-classe}", h.GetByID).Methods(http.MethodGet)

	// ✅ Route sottoclassi ANNIDATE sotto classi
	router.HandleFunc("/classi/{id-classe}/sotto-classi", h.GetSottoclassi).Methods(http.MethodGet)
	router.HandleFunc("/classi/{id-classe}/sotto-classi/{id-sotto-classe}", h.GetSottoclasseByID).Methods(http.MethodGet)
}

// ---------------------------------------------------------------------------
// GET /classi
// ---------------------------------------------------------------------------

func (h *ClassiHTTPHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	filtri := classi.FiltriClassi{
		Limit:  20,
		Offset: 0,
	}

	if nome := q.Get("nome"); nome != "" {
		filtri.Nome = &nome
	}

	if dado := q.Get("dado-vita"); dado != "" {
		filtri.DadoVita = &dado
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

	if lista.Classi == nil {
		lista.Classi = []classi.Classe{}
	}

	writeJSON(w, http.StatusOK, lista)
}

// ---------------------------------------------------------------------------
// GET /classi/{id-classe}
// ---------------------------------------------------------------------------

func (h *ClassiHTTPHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := strings.TrimSpace(vars["id-classe"])

	if id == "" {
		writeError(w, http.StatusBadRequest, "id-classe mancante")
		return
	}

	c, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, classi.ErrClasseNotFound) {
			writeError(w, http.StatusNotFound, "classe non trovata")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, c)
}

// ---------------------------------------------------------------------------
// GET /classi/{id-classe}/sotto-classi
// ---------------------------------------------------------------------------

func (h *ClassiHTTPHandler) GetSottoclassi(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idClasse := strings.TrimSpace(vars["id-classe"])

	if idClasse == "" {
		writeError(w, http.StatusBadRequest, "id-classe mancante")
		return
	}

	q := r.URL.Query()

	filtri := classi.FiltriSottoclassi{
		Limit:  20,
		Offset: 0,
	}

	if nome := q.Get("nome"); nome != "" {
		filtri.Nome = &nome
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

	lista, err := h.svc.GetSottoclassiByClasse(r.Context(), idClasse, filtri)
	if err != nil {
		if errors.Is(err, classi.ErrClasseNotFound) {
			writeError(w, http.StatusNotFound, "classe non trovata")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if lista.Sottoclassi == nil {
		lista.Sottoclassi = []classi.SottoClasse{}
	}

	writeJSON(w, http.StatusOK, lista)
}

// ---------------------------------------------------------------------------
// GET /classi/{id-classe}/sotto-classi/{id-sotto-classe}
// ---------------------------------------------------------------------------

func (h *ClassiHTTPHandler) GetSottoclasseByID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	idClasse := strings.TrimSpace(vars["id-classe"])
	idSottoclasse := strings.TrimSpace(vars["id-sotto-classe"])

	if idClasse == "" {
		writeError(w, http.StatusBadRequest, "id-classe mancante")
		return
	}

	if idSottoclasse == "" {
		writeError(w, http.StatusBadRequest, "id-sotto-classe mancante")
		return
	}

	sc, err := h.svc.GetSottoclasseByID(r.Context(), idClasse, idSottoclasse)
	if err != nil {
		if errors.Is(err, classi.ErrClasseNotFound) {
			writeError(w, http.StatusNotFound, "classe non trovata")
			return
		}
		if errors.Is(err, classi.ErrSottoclasseNotFound) {
			writeError(w, http.StatusNotFound, "sottoclasse non trovata")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, sc)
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
