package transports

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
	"quintaedizione.api/internal/incantesimi"
)

type IncantesimiHTTPHandler struct {
	svc incantesimi.Service
}

func NewIncantesimiHTTPHandler(svc incantesimi.Service) *IncantesimiHTTPHandler {
	return &IncantesimiHTTPHandler{svc: svc}
}

func (h *IncantesimiHTTPHandler) RegisterRoutes(router *mux.Router) {
	router.HandleFunc("/incantesimi", h.GetAll).Methods(http.MethodGet)
	router.HandleFunc("/incantesimi/{id}", h.GetByID).Methods(http.MethodGet)
}

// ---------------------------------------------------------------------------
// GET /incantesimi
// ---------------------------------------------------------------------------

func (h *IncantesimiHTTPHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	filtri := incantesimi.FiltriIncantesimi{
		Limit:  20,
		Offset: 0,
	}

	if nome := q.Get("nome"); nome != "" {
		filtri.Nome = &nome
	}

	if livStr := q.Get("livello"); livStr != "" {
		if lv, err := strconv.Atoi(livStr); err == nil {
			filtri.Livello = &lv
		}
	}

	if scuola := q.Get("scuola-di-magia"); scuola != "" {
		filtri.ScuolaDiMagia = &scuola
	}

	if tempo := q.Get("tempo-di-lancio"); tempo != "" {
		filtri.TempoDiLancio = &tempo
	}

	if concStr := q.Get("concentrazione"); concStr != "" {
		conc := concStr == "true"
		filtri.Concentrazione = &conc
	}

	if ritStr := q.Get("rituale"); ritStr != "" {
		rit := ritStr == "true"
		filtri.Rituale = &rit
	}

	if durata := q.Get("durata"); durata != "" {
		filtri.Durata = &durata
	}

	if comp := q["componenti"]; len(comp) > 0 {
		filtri.Componenti = comp
	}

	// classi ripetuto (classi=a&classi=b) o separato da virgole (classi=a,b)
	for _, v := range q["classi"] {
		for _, c := range strings.Split(v, ",") {
			if c = strings.TrimSpace(c); c != "" {
				filtri.Classi = append(filtri.Classi, c)
			}
		}
	}
	switch modo := q.Get("classi-modo"); modo {
	case "", "tutte":
	case "almeno-una":
		filtri.ClassiAlmenoUna = true
	default:
		writeError(w, http.StatusBadRequest, `classi-modo è "tutte" oppure "almeno-una"`)
		return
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

	if lista.Incantesimi == nil {
		lista.Incantesimi = []incantesimi.Incantesimo{}
	}

	writeJSON(w, http.StatusOK, lista)
}

// ---------------------------------------------------------------------------
// GET /incantesimi/{id}
// ---------------------------------------------------------------------------

func (h *IncantesimiHTTPHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := strings.TrimSpace(vars["id"])

	if id == "" {
		writeError(w, http.StatusBadRequest, "id incantesimo mancante")
		return
	}

	inc, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, incantesimi.ErrIncantesimoNotFound) {
			writeError(w, http.StatusNotFound, "incantesimo non trovato")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, inc)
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
