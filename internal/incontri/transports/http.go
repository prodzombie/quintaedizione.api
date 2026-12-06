package transports

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
	"quintaedizione.api/internal/common"
	"quintaedizione.api/internal/contenuti"
	"quintaedizione.api/internal/incontri"
	mostritransports "quintaedizione.api/internal/mostri/transports"
	"quintaedizione.api/internal/oauth2"
)

type IncontriHTTPHandler struct {
	svc incontri.Service
}

func NewIncontriHTTPHandler(svc incontri.Service) *IncontriHTTPHandler {
	return &IncontriHTTPHandler{svc: svc}
}

func (h *IncontriHTTPHandler) RegisterRoutes(router *mux.Router) {
	router.HandleFunc("/incontri/budget-pe", h.BudgetPE).Methods(http.MethodGet)
	router.HandleFunc("/incontri/calcolo", h.Calcolo).Methods(http.MethodPost)
	router.HandleFunc("/incontri/mostri", h.Mostri).Methods(http.MethodGet)
}

// conChiamante mette nel contesto chi sta chiamando: decide quali mostri
// degli utenti può vedere.
func conChiamante(r *http.Request) context.Context {
	claims := oauth2.GetClaims(r)
	if claims == nil || claims.OwnerID == "" {
		return r.Context()
	}
	return contenuti.ConChiamante(r.Context(), contenuti.Chiamante{
		OwnerType: claims.OwnerType, OwnerID: claims.OwnerID,
		Admin: oauth2.HasScope(claims.Scopes, "admin"),
	})
}

// GET /incontri/budget-pe
func (h *IncontriHTTPHandler) BudgetPE(w http.ResponseWriter, r *http.Request) {
	risposta, err := h.svc.BudgetPE(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, risposta)
}

// POST /incontri/calcolo
func (h *IncontriHTTPHandler) Calcolo(w http.ResponseWriter, r *http.Request) {
	var req incontri.RichiestaCalcolo
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "body non valido: "+err.Error())
		return
	}
	risposta, err := h.svc.Calcola(conChiamante(r), req)
	if err != nil {
		var errReq *incontri.ErrRichiesta
		var errMostro *incontri.ErrMostroNonTrovato
		switch {
		case errors.As(err, &errReq):
			writeError(w, http.StatusBadRequest, err.Error())
		case errors.As(err, &errMostro):
			writeError(w, http.StatusNotFound, err.Error())
		default:
			writeError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}
	writeJSON(w, http.StatusOK, risposta)
}

// GET /incontri/mostri?nome=&tipo-creatura=&taglia=&grado-sfida=&pe-massimo=&$limit=&$offset=
func (h *IncontriHTTPHandler) Mostri(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := incontri.FiltriMostri{
		Nome:         strings.TrimSpace(q.Get("nome")),
		TipoCreatura: q.Get("tipo-creatura"),
		Habitat:      strings.TrimSpace(q.Get("habitat")),
		Taglia:       q.Get("taglia"),
	}
	if f.TipoCreatura != "" && !common.TipoCreatura(f.TipoCreatura).Valid() {
		writeError(w, http.StatusBadRequest, "tipo-creatura non valido")
		return
	}
	if f.Taglia != "" && !common.Taglia(f.Taglia).Valid() {
		writeError(w, http.StatusBadRequest, "taglia non valida")
		return
	}
	if v := q.Get("grado-sfida"); v != "" {
		gs, ok := mostritransports.ParseGradoSfida(v)
		if !ok {
			writeError(w, http.StatusBadRequest, "grado-sfida non valido")
			return
		}
		f.GradoSfida = &gs
	}
	interi := map[string]*int{"$limit": &f.Limit, "$offset": &f.Offset}
	for nome, destinazione := range interi {
		if v := q.Get(nome); v != "" {
			n, err := strconv.Atoi(v)
			if err != nil || n < 0 {
				writeError(w, http.StatusBadRequest, nome+" deve essere un numero intero non negativo")
				return
			}
			*destinazione = n
		}
	}
	if v := q.Get("pe-massimo"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			writeError(w, http.StatusBadRequest, "pe-massimo deve essere un numero intero")
			return
		}
		f.PEMassimo = &n
	}
	f.Fonte = q.Get("fonte")
	risposta, err := h.svc.ElencoMostri(conChiamante(r), f)
	if err != nil {
		var errReq *incontri.ErrRichiesta
		if errors.As(err, &errReq) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, risposta)
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"errore": msg})
}
