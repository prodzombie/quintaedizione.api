package transports

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/gorilla/mux"
	"quintaedizione.api/internal/contenuti"
	"quintaedizione.api/internal/oauth2"
	"quintaedizione.api/internal/personaggi"
)

type PersonaggiHTTPHandler struct {
	svc personaggi.Service
}

func NewPersonaggiHTTPHandler(svc personaggi.Service) *PersonaggiHTTPHandler {
	return &PersonaggiHTTPHandler{svc: svc}
}

func (h *PersonaggiHTTPHandler) RegisterRoutes(router *mux.Router) {
	router.HandleFunc("/personaggi/calcolo", h.Calcolo).Methods(http.MethodPost)
}

// POST /personaggi/calcolo
func (h *PersonaggiHTTPHandler) Calcolo(w http.ResponseWriter, r *http.Request) {
	var p personaggi.Personaggio
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&p); err != nil {
		writeError(w, http.StatusBadRequest, "body non valido: "+err.Error())
		return
	}
	// chi chiama va nel contesto: classi, sottoclassi e incantesimi possono
	// essere contenuti di utenti, che non tutti vedono
	ctx := r.Context()
	if claims := oauth2.GetClaims(r); claims != nil && claims.OwnerID != "" {
		ctx = contenuti.ConChiamante(ctx, contenuti.Chiamante{OwnerType: claims.OwnerType, OwnerID: claims.OwnerID,
			Admin: oauth2.HasScope(claims.Scopes, "admin")})
	}
	scheda, err := h.svc.Calcola(ctx, p)
	if err != nil {
		var richiesta *personaggi.ErrRichiesta
		if errors.As(err, &richiesta) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, scheda)
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"errore": msg})
}
