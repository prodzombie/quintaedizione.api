package transports

import (
    "encoding/json"
    "errors"
    "net/http"
    "strconv"
    "strings"

    "github.com/gorilla/mux"
    "quintaedizione.api/internal/condizioni"
)

type CondizioniHTTPHandler struct {
    svc condizioni.Service
}

func NewCondizioniHTTPHandler(svc condizioni.Service) *CondizioniHTTPHandler {
    return &CondizioniHTTPHandler{svc: svc}
}

func (h *CondizioniHTTPHandler) RegisterRoutes(router *mux.Router) {
    router.HandleFunc("/condizioni", h.GetAll).Methods(http.MethodGet)
    router.HandleFunc("/condizioni/{id-condizione}", h.GetByID).Methods(http.MethodGet)
}

// ---------------------------------------------------------------------------
// GET /condizioni
// ---------------------------------------------------------------------------

func (h *CondizioniHTTPHandler) GetAll(w http.ResponseWriter, r *http.Request) {
    q := r.URL.Query()

    filtri := condizioni.FiltriBG{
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

    lista, err := h.svc.GetAll(r.Context(), filtri)
    if err != nil {
        writeError(w, http.StatusInternalServerError, err.Error())
        return
    }

    if lista.Condizioni == nil {
        lista.Condizioni = []condizioni.Condizione{}
    }

    writeJSON(w, http.StatusOK, lista)
}

// ---------------------------------------------------------------------------
// GET /condizioni/{id-condizione}
// ---------------------------------------------------------------------------

func (h *CondizioniHTTPHandler) GetByID(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    id := strings.TrimSpace(vars["id-condizione"])

    if id == "" {
        writeError(w, http.StatusBadRequest, "id-condizione mancante")
        return
    }

    m, err := h.svc.GetByID(r.Context(), id)
    if err != nil {
        if errors.Is(err, condizioni.ErrCondizioneNotFound) {
            writeError(w, http.StatusNotFound, "condizione non trovata")
            return
        }
        writeError(w, http.StatusInternalServerError, err.Error())
        return
    }

    writeJSON(w, http.StatusOK, m)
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