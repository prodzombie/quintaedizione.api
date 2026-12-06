package transports

import (
    "encoding/json"
    "errors"
    "net/http"
    "strconv"
    "strings"

    "github.com/gorilla/mux"
    "quintaedizione.api/internal/background"
)

type BackgroundHTTPHandler struct {
    svc background.Service
}

func NewBackgroundHTTPHandler(svc background.Service) *BackgroundHTTPHandler {
    return &BackgroundHTTPHandler{svc: svc}
}

func (h *BackgroundHTTPHandler) RegisterRoutes(router *mux.Router) {
    router.HandleFunc("/background", h.GetAll).Methods(http.MethodGet)
    router.HandleFunc("/background/{id-background}", h.GetByID).Methods(http.MethodGet)
}

// ---------------------------------------------------------------------------
// GET /background
// ---------------------------------------------------------------------------

func (h *BackgroundHTTPHandler) GetAll(w http.ResponseWriter, r *http.Request) {
    q := r.URL.Query()

    filtri := background.FiltriBG{
        Limit:  20,
        Offset: 0,
    }

    // nome
    if nome := q.Get("nome"); nome != "" {
        filtri.Nome = &nome
    }

    // caratteristica-associata (array)
    if cars := q["caratteristica-associata"]; len(cars) > 0 {
        filtri.CaratteristicheAssociate = cars
    }

    // documentazione-di-riferimento (array)
    if docs := q["documentazione-di-riferimento"]; len(docs) > 0 {
        filtri.DocumentazioneRiferimento = docs
    }

    // sort
    if sort := q.Get("sort"); sort == "asc" || sort == "desc" {
        filtri.Sort = &sort
    }

    // $limit
    if limitStr := q.Get("$limit"); limitStr != "" {
        if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
            filtri.Limit = l
        }
    }

    // $offset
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

    // Normalizza slice nil → array vuoto
    if lista.Background == nil {
        lista.Background = []background.Background{}
    }

    writeJSON(w, http.StatusOK, lista)
}

// ---------------------------------------------------------------------------
// GET /background/{id-background}
// ---------------------------------------------------------------------------

func (h *BackgroundHTTPHandler) GetByID(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    id := strings.TrimSpace(vars["id-background"])

    if id == "" {
        writeError(w, http.StatusBadRequest, "id-background mancante")
        return
    }

    bg, err := h.svc.GetByID(r.Context(), id)
    if err != nil {
        if errors.Is(err, background.ErrBackgroundNotFound) {
            writeError(w, http.StatusNotFound, "background non trovato")
            return
        }
        writeError(w, http.StatusInternalServerError, err.Error())
        return
    }

    writeJSON(w, http.StatusOK, bg)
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