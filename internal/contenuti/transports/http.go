package transports

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"quintaedizione.api/internal/contenuti"
	"quintaedizione.api/internal/oauth2"
)

type ContenutiHTTPHandler struct {
	svc contenuti.Service
}

func NewContenutiHTTPHandler(svc contenuti.Service) *ContenutiHTTPHandler {
	return &ContenutiHTTPHandler{svc: svc}
}

func (h *ContenutiHTTPHandler) RegisterRoutes(router *mux.Router) {
	router.HandleFunc("/contenuti", h.Elenca).Methods(http.MethodGet)
	router.HandleFunc("/contenuti", h.Crea).Methods(http.MethodPost)
	router.HandleFunc("/contenuti/{id-contenuto}", h.Leggi).Methods(http.MethodGet)
	router.HandleFunc("/contenuti/{id-contenuto}", h.Modifica).Methods(http.MethodPut)
	router.HandleFunc("/contenuti/{id-contenuto}", h.Elimina).Methods(http.MethodDelete)
	router.HandleFunc("/contenuti/{id-contenuto}/richiesta-pubblicazione", h.RichiediPubblicazione).Methods(http.MethodPost)
	router.HandleFunc("/contenuti/{id-contenuto}/decisione", h.Decidi).Methods(http.MethodPost)
}

// chiamante ricava chi sta chiamando dai claims del token (il middleware di
// autenticazione è applicato a tutto /rest).
func chiamante(r *http.Request) (contenuti.Chiamante, bool) {
	claims := oauth2.GetClaims(r)
	if claims == nil || claims.OwnerID == "" {
		return contenuti.Chiamante{}, false
	}
	return contenuti.Chiamante{
		OwnerType: claims.OwnerType, OwnerID: claims.OwnerID,
		Admin: oauth2.HasScope(claims.Scopes, "admin"),
	}, true
}

func (h *ContenutiHTTPHandler) Elenca(w http.ResponseWriter, r *http.Request) {
	chi, ok := chiamante(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "token non valido")
		return
	}
	q := r.URL.Query()
	f := contenuti.Filtri{Tipo: q.Get("tipo"), Ambito: q.Get("ambito"), Nome: q.Get("nome"), ClasseAssociata: q.Get("id-classe-associata"), Ruolo: q.Get("ruolo")}
	for nome, destinazione := range map[string]*int{"$limit": &f.Limit, "$offset": &f.Offset} {
		if v := q.Get(nome); v != "" {
			n, err := strconv.Atoi(v)
			if err != nil || n < 0 {
				writeError(w, http.StatusBadRequest, nome+" deve essere un numero intero non negativo")
				return
			}
			*destinazione = n
		}
	}
	elenco, err := h.svc.Elenca(r.Context(), chi, f)
	if err != nil {
		rispondiErrore(w, err)
		return
	}
	writeJSON(w, http.StatusOK, elenco)
}

func (h *ContenutiHTTPHandler) Crea(w http.ResponseWriter, r *http.Request) {
	chi, ok := chiamante(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "token non valido")
		return
	}
	var req contenuti.NuovoContenuto
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "body non valido: "+err.Error())
		return
	}
	c, err := h.svc.Crea(r.Context(), chi, req)
	if err != nil {
		rispondiErrore(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, c)
}

func (h *ContenutiHTTPHandler) Leggi(w http.ResponseWriter, r *http.Request) {
	chi, ok := chiamante(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "token non valido")
		return
	}
	c, err := h.svc.Leggi(r.Context(), chi, mux.Vars(r)["id-contenuto"])
	if err != nil {
		rispondiErrore(w, err)
		return
	}
	writeJSON(w, http.StatusOK, c)
}

func (h *ContenutiHTTPHandler) Modifica(w http.ResponseWriter, r *http.Request) {
	chi, ok := chiamante(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "token non valido")
		return
	}
	var req contenuti.ModificaContenuto
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "body non valido: "+err.Error())
		return
	}
	c, err := h.svc.Modifica(r.Context(), chi, mux.Vars(r)["id-contenuto"], req)
	if err != nil {
		rispondiErrore(w, err)
		return
	}
	writeJSON(w, http.StatusOK, c)
}

func (h *ContenutiHTTPHandler) Elimina(w http.ResponseWriter, r *http.Request) {
	chi, ok := chiamante(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "token non valido")
		return
	}
	if err := h.svc.Elimina(r.Context(), chi, mux.Vars(r)["id-contenuto"]); err != nil {
		rispondiErrore(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *ContenutiHTTPHandler) RichiediPubblicazione(w http.ResponseWriter, r *http.Request) {
	chi, ok := chiamante(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "token non valido")
		return
	}
	c, err := h.svc.RichiediPubblicazione(r.Context(), chi, mux.Vars(r)["id-contenuto"])
	if err != nil {
		rispondiErrore(w, err)
		return
	}
	writeJSON(w, http.StatusOK, c)
}

func (h *ContenutiHTTPHandler) Decidi(w http.ResponseWriter, r *http.Request) {
	chi, ok := chiamante(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "token non valido")
		return
	}
	var d contenuti.Decisione
	if err := json.NewDecoder(r.Body).Decode(&d); err != nil {
		writeError(w, http.StatusBadRequest, "body non valido: "+err.Error())
		return
	}
	c, err := h.svc.Decidi(r.Context(), chi, mux.Vars(r)["id-contenuto"], d)
	if err != nil {
		rispondiErrore(w, err)
		return
	}
	writeJSON(w, http.StatusOK, c)
}

func rispondiErrore(w http.ResponseWriter, err error) {
	var errReq *contenuti.ErrRichiesta
	var errStato *contenuti.ErrStato
	switch {
	case errors.As(err, &errReq):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.As(err, &errStato):
		writeError(w, http.StatusConflict, err.Error())
	case errors.Is(err, contenuti.ErrNonTrovato):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, contenuti.ErrVietato):
		writeError(w, http.StatusForbidden, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, err.Error())
	}
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"errore": msg})
}
