package transports

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
	"quintaedizione.api/internal/mostri"
)

type MostriHTTPHandler struct {
	svc mostri.Service
}

func NewMostriHTTPHandler(svc mostri.Service) *MostriHTTPHandler {
	return &MostriHTTPHandler{svc: svc}
}

func (h *MostriHTTPHandler) RegisterRoutes(router *mux.Router) {
	router.HandleFunc("/mostri", h.GetAll).Methods(http.MethodGet)
	router.HandleFunc("/mostri/{id}", h.GetByID).Methods(http.MethodGet)
}

func (h *MostriHTTPHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	filtri := mostri.FiltriMostri{
		Limit:  20,
		Offset: 0,
	}

	if nome := q.Get("nome"); nome != "" {
		filtri.Nome = &nome
	}

	if tc := q.Get("tipo-creatura"); tc != "" {
		filtri.TipoCreatura = &tc
	}
	if h := q.Get("habitat"); h != "" {
		filtri.Habitat = &h
	}

	if gsStr := q.Get("grado-sfida"); gsStr != "" {
		if gs, ok := ParseGradoSfida(gsStr); ok {
			filtri.GradoSfida = &gs
		}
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

	if lista.Mostri == nil {
		lista.Mostri = []mostri.Mostro{}
	}

	writeJSON(w, http.StatusOK, lista)
}

func (h *MostriHTTPHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := strings.TrimSpace(vars["id"])

	if id == "" {
		writeError(w, http.StatusBadRequest, "id mostro mancante")
		return
	}

	m, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, mostri.ErrMostroNotFound) {
			writeError(w, http.StatusNotFound, "mostro non trovato")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, m)
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"errore": msg})
}
