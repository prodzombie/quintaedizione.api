package transports

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/gorilla/mux"
	"quintaedizione.api/internal/common"
	"quintaedizione.api/internal/mostri"
)

// AnalisiHTTPHandler: statistiche del catalogo per GS e stima del GS. Le
// rotte vanno registrate prima di /mostri/{id-mostro}, che altrimenti
// prenderebbe «statistiche» per un id.
type AnalisiHTTPHandler struct{ a *mostri.Analisi }

func NewAnalisiHTTPHandler(a *mostri.Analisi) *AnalisiHTTPHandler { return &AnalisiHTTPHandler{a: a} }

func (h *AnalisiHTTPHandler) RegisterRoutes(router *mux.Router) {
	router.HandleFunc("/mostri/statistiche", h.statistiche).Methods(http.MethodGet)
	router.HandleFunc("/mostri/stima-gs", h.stima).Methods(http.MethodPost)
}

// GET /mostri/statistiche?grado-sfida=&tipo-creatura=
func (h *AnalisiHTTPHandler) statistiche(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	var gs *float64
	if s := strings.TrimSpace(q.Get("grado-sfida")); s != "" {
		v, err := strconv.ParseFloat(strings.Replace(s, ",", ".", 1), 64)
		if err != nil || v < 0 {
			writeError(w, http.StatusBadRequest, "grado-sfida non valido")
			return
		}
		gs = &v
	}
	tipo := q.Get("tipo-creatura")
	if tipo != "" && !common.TipoCreatura(tipo).Valid() {
		writeError(w, http.StatusBadRequest, "tipo-creatura non valido")
		return
	}
	out, err := h.a.Statistiche(r.Context(), gs, tipo)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// POST /mostri/stima-gs: il corpo è un mostro (schema DatiMostro)
func (h *AnalisiHTTPHandler) stima(w http.ResponseWriter, r *http.Request) {
	corpo, err := io.ReadAll(io.LimitReader(r.Body, 2<<20))
	if err != nil {
		writeError(w, http.StatusBadRequest, "corpo non leggibile")
		return
	}
	var m mostri.Mostro
	if err := json.NewDecoder(bytes.NewReader(corpo)).Decode(&m); err != nil {
		writeError(w, http.StatusBadRequest, "mostro non valido: "+strings.TrimPrefix(err.Error(), "json: "))
		return
	}
	if m.PuntiFerita == nil || *m.PuntiFerita < 1 {
		writeError(w, http.StatusBadRequest, "servono i punti-ferita per stimare il grado sfida")
		return
	}
	out, err := h.a.StimaGS(r.Context(), m)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, out)
}
