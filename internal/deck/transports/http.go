package transports

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
	"quintaedizione.api/internal/contenuti"
	"quintaedizione.api/internal/deck"
	"quintaedizione.api/internal/oauth2"
)

type DeckHTTPHandler struct {
	svc deck.Service
}

func NewDeckHTTPHandler(svc deck.Service) *DeckHTTPHandler {
	return &DeckHTTPHandler{svc: svc}
}

func (h *DeckHTTPHandler) RegisterRoutes(router *mux.Router) {
	router.HandleFunc("/incantesimi/disponibili", h.Disponibili).Methods(http.MethodPost)
	router.HandleFunc("/incantesimi/carte", h.Carte).Methods(http.MethodPost)
}

// chiamante ricava chi sta chiamando dai claims del token: serve a decidere
// quali incantesimi degli utenti può vedere.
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

func (h *DeckHTTPHandler) Disponibili(w http.ResponseWriter, r *http.Request) {
	chi, ok := chiamante(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "token non valido")
		return
	}
	var req deck.RichiestaDisponibili
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "body non valido: "+err.Error())
		return
	}
	risposta, err := h.svc.Disponibili(r.Context(), chi, req)
	if err != nil {
		rispondiErrore(w, err)
		return
	}
	writeJSON(w, http.StatusOK, risposta)
}

func (h *DeckHTTPHandler) Carte(w http.ResponseWriter, r *http.Request) {
	chi, ok := chiamante(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "token non valido")
		return
	}
	var req deck.RichiestaCarte
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "body non valido: "+err.Error())
		return
	}
	carte, err := h.svc.Carte(r.Context(), chi, req)
	if err != nil {
		rispondiErrore(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", `attachment; filename="carte-incantesimi.pdf"`)
	w.Header().Set("Content-Length", strconv.Itoa(len(carte.PDF)))
	if len(carte.Abbreviate) > 0 {
		w.Header().Set("X-Carte-Abbreviate", strings.Join(carte.Abbreviate, ","))
	}
	w.WriteHeader(http.StatusOK)
	w.Write(carte.PDF)
}

func rispondiErrore(w http.ResponseWriter, err error) {
	var errReq *deck.ErrRichiesta
	var errContenuti *contenuti.ErrRichiesta
	switch {
	case errors.As(err, &errReq), errors.As(err, &errContenuti):
		writeError(w, http.StatusBadRequest, err.Error())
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
