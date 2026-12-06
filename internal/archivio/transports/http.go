package transports

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/gorilla/mux"
	"quintaedizione.api/internal/archivio"
	"quintaedizione.api/internal/oauth2"
)

// ArchivioHTTPHandler espone l'archivio delle applicazioni:
//
//	GET    /archivio/{strumento}                 elenco dei documenti di chi chiama
//	GET    /archivio/{strumento}/{id-documento}  il documento
//	PUT    /archivio/{strumento}/{id-documento}  salva (crea o sostituisce)
//	DELETE /archivio/{strumento}/{id-documento}
//	POST   /immagini                             carica un'immagine (il corpo è l'immagine)
//	GET    /immagini/{nome}                      l'immagine
type ArchivioHTTPHandler struct {
	svc *archivio.Service
}

func NewArchivioHTTPHandler(svc *archivio.Service) *ArchivioHTTPHandler {
	return &ArchivioHTTPHandler{svc: svc}
}

func (h *ArchivioHTTPHandler) RegisterRoutes(router *mux.Router) {
	router.HandleFunc("/archivio/{strumento}", h.Elenca).Methods(http.MethodGet)
	router.HandleFunc("/archivio/{strumento}/{id-documento}", h.Leggi).Methods(http.MethodGet)
	router.HandleFunc("/archivio/{strumento}/{id-documento}", h.Salva).Methods(http.MethodPut)
	router.HandleFunc("/archivio/{strumento}/{id-documento}", h.Elimina).Methods(http.MethodDelete)
	router.HandleFunc("/immagini", h.CaricaImmagine).Methods(http.MethodPost)
	router.HandleFunc("/immagini/{nome}", h.LeggiImmagine).Methods(http.MethodGet)
}

// proprietario: chi chiama, dai claims del token (il middleware di
// autenticazione è applicato a tutto /rest)
func proprietario(r *http.Request) (archivio.Proprietario, bool) {
	claims := oauth2.GetClaims(r)
	if claims == nil || claims.OwnerID == "" {
		return archivio.Proprietario{}, false
	}
	return archivio.Proprietario{OwnerType: claims.OwnerType, OwnerID: claims.OwnerID}, true
}

func (h *ArchivioHTTPHandler) Elenca(w http.ResponseWriter, r *http.Request) {
	p, ok := proprietario(r)
	if !ok {
		scriviErrore(w, http.StatusUnauthorized, "token non valido")
		return
	}
	elenco, err := h.svc.Elenca(r.Context(), p, mux.Vars(r)["strumento"])
	if err != nil {
		rispondiErrore(w, err)
		return
	}
	scriviJSON(w, http.StatusOK, map[string]interface{}{"numero-di-elementi": len(elenco), "documenti": elenco})
}

func (h *ArchivioHTTPHandler) Leggi(w http.ResponseWriter, r *http.Request) {
	p, ok := proprietario(r)
	if !ok {
		scriviErrore(w, http.StatusUnauthorized, "token non valido")
		return
	}
	v := mux.Vars(r)
	dati, err := h.svc.Leggi(r.Context(), p, v["strumento"], v["id-documento"])
	if err != nil {
		rispondiErrore(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(dati)
}

func (h *ArchivioHTTPHandler) Salva(w http.ResponseWriter, r *http.Request) {
	p, ok := proprietario(r)
	if !ok {
		scriviErrore(w, http.StatusUnauthorized, "token non valido")
		return
	}
	corpo, err := io.ReadAll(http.MaxBytesReader(w, r.Body, archivio.MaxDocumento+1))
	if err != nil || len(corpo) > archivio.MaxDocumento {
		scriviErrore(w, http.StatusRequestEntityTooLarge, "documento troppo grande")
		return
	}
	v := mux.Vars(r)
	salvato, err := h.svc.Salva(r.Context(), p, v["strumento"], v["id-documento"], corpo)
	if err != nil {
		rispondiErrore(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(salvato)
}

func (h *ArchivioHTTPHandler) Elimina(w http.ResponseWriter, r *http.Request) {
	p, ok := proprietario(r)
	if !ok {
		scriviErrore(w, http.StatusUnauthorized, "token non valido")
		return
	}
	v := mux.Vars(r)
	if err := h.svc.Elimina(r.Context(), p, v["strumento"], v["id-documento"]); err != nil {
		rispondiErrore(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *ArchivioHTTPHandler) CaricaImmagine(w http.ResponseWriter, r *http.Request) {
	p, ok := proprietario(r)
	if !ok {
		scriviErrore(w, http.StatusUnauthorized, "token non valido")
		return
	}
	dati, err := io.ReadAll(http.MaxBytesReader(w, r.Body, archivio.MaxImmagine+1))
	if err != nil || len(dati) > archivio.MaxImmagine {
		scriviErrore(w, http.StatusRequestEntityTooLarge, "immagine troppo grande")
		return
	}
	nome, err := h.svc.SalvaImmagine(r.Context(), p, dati)
	if err != nil {
		rispondiErrore(w, err)
		return
	}
	scriviJSON(w, http.StatusCreated, map[string]string{"nome": nome})
}

func (h *ArchivioHTTPHandler) LeggiImmagine(w http.ResponseWriter, r *http.Request) {
	p, ok := proprietario(r)
	if !ok {
		scriviErrore(w, http.StatusUnauthorized, "token non valido")
		return
	}
	img, err := h.svc.LeggiImmagine(r.Context(), p, mux.Vars(r)["nome"])
	if err != nil {
		rispondiErrore(w, err)
		return
	}
	// il nome è l'impronta del contenuto: l'immagine non cambia mai
	w.Header().Set("Content-Type", img.Tipo)
	w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
	w.WriteHeader(http.StatusOK)
	w.Write(img.Contenuto)
}

func rispondiErrore(w http.ResponseWriter, err error) {
	var richiesta *archivio.ErrRichiesta
	switch {
	case errors.As(err, &richiesta):
		scriviErrore(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, archivio.ErrNonTrovato):
		scriviErrore(w, http.StatusNotFound, "non trovato")
	default:
		scriviErrore(w, http.StatusInternalServerError, err.Error())
	}
}

func scriviJSON(w http.ResponseWriter, stato int, dati interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(stato)
	json.NewEncoder(w).Encode(dati)
}

func scriviErrore(w http.ResponseWriter, stato int, messaggio string) {
	scriviJSON(w, stato, map[string]string{"errore": messaggio})
}
