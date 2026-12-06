package transports

import (
    "encoding/json"
    "errors"
    "net/http"
    "strconv"
    "strings"

    "github.com/gorilla/mux"
    "quintaedizione.api/internal/linguaggi"
)

type LinguaggiHTTPHandler struct {
    svc linguaggi.Service
}

func NewLinguaggiHTTPHandler(svc linguaggi.Service) *LinguaggiHTTPHandler {
    return &LinguaggiHTTPHandler{svc: svc}
}

func (h *LinguaggiHTTPHandler) RegisterRoutes(router *mux.Router) {
    router.HandleFunc("/linguaggi", h.GetAll).Methods(http.MethodGet)
    router.HandleFunc("/linguaggi/{id-linguaggio}", h.GetByID).Methods(http.MethodGet)
}

// ---------------------------------------------------------------------------
// GET /linguaggi
// ---------------------------------------------------------------------------

func (h *LinguaggiHTTPHandler) GetAll(w http.ResponseWriter, r *http.Request) {
    q := r.URL.Query()

    filtri := linguaggi.FiltriBG{
        Limit:  20,
        Offset: 0,
    }

    if nome := q.Get("nome"); nome != "" {
        filtri.Nome = &nome
    }

    if specieAssociata := q.Get("specie-associata"); specieAssociata != "" {
        filtri.SpecieAssociata = &specieAssociata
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

    if lista.Linguaggi == nil {
        lista.Linguaggi = []linguaggi.Linguaggio{}
    }

    writeJSON(w, http.StatusOK, lista)
}

// ---------------------------------------------------------------------------
// GET /linguaggi/{id-linguaggio}
// ---------------------------------------------------------------------------

func (h *LinguaggiHTTPHandler) GetByID(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    id := strings.TrimSpace(vars["id-linguaggio"])

    if id == "" {
        writeError(w, http.StatusBadRequest, "id-linguaggio mancante")
        return
    }

    m, err := h.svc.GetByID(r.Context(), id)
    if err != nil {
        if errors.Is(err, linguaggi.ErrLinguaggioNotFound) {
            writeError(w, http.StatusNotFound, "linguaggio non trovata")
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