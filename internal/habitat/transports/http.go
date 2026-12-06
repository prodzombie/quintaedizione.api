package transports

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"quintaedizione.api/internal/habitat"
)

type HTTPHandler struct{ svc *habitat.Service }

func NewHTTPHandler(svc *habitat.Service) *HTTPHandler { return &HTTPHandler{svc: svc} }

func (h *HTTPHandler) RegisterRoutes(router *mux.Router) {
	router.HandleFunc("/habitat", h.elenca).Methods(http.MethodGet)
	router.HandleFunc("/habitat/{id-habitat}", h.leggi).Methods(http.MethodGet)
}

// GET /habitat
func (h *HTTPHandler) elenca(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := habitat.Filtri{Nome: q.Get("nome")}
	f.Limit, _ = strconv.Atoi(q.Get("$limit"))
	f.Offset, _ = strconv.Atoi(q.Get("$offset"))
	elenco, err := h.svc.Elenca(r.Context(), f)
	if err != nil {
		scriviErrore(w, http.StatusInternalServerError, err.Error())
		return
	}
	scriviJSON(w, http.StatusOK, elenco)
}

// GET /habitat/{id-habitat}
func (h *HTTPHandler) leggi(w http.ResponseWriter, r *http.Request) {
	v, err := h.svc.Leggi(r.Context(), mux.Vars(r)["id-habitat"])
	if errors.Is(err, habitat.ErrNonTrovato) {
		scriviErrore(w, http.StatusNotFound, err.Error())
		return
	}
	if err != nil {
		scriviErrore(w, http.StatusInternalServerError, err.Error())
		return
	}
	scriviJSON(w, http.StatusOK, v)
}

func scriviJSON(w http.ResponseWriter, stato int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(stato)
	json.NewEncoder(w).Encode(v)
}

func scriviErrore(w http.ResponseWriter, stato int, msg string) {
	scriviJSON(w, stato, map[string]string{"errore": msg})
}
