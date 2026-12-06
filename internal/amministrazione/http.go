// Package amministrazione espone in REST l'accesso degli utenti e le azioni
// dell'amministratore (fase 6 dello Studio, decisioni dell'utente del 24/11 e
// del 5/12/2026). Prima esistevano solo come pagine della webui, tolta con la
// fase 7: con questi endpoint lo Studio fa accesso e amministrazione.
//
//	GET  /rest/io                     chi sta chiamando (utente o client), con gli strumenti
//	POST /rest/io/password            cambio password dell'utente (anche quella provvisoria)
//	POST /rest/registrazioni          richiesta di registrazione di un utente (scope prima-parte)
//	GET  /rest/admin/utenti           utenti (?stato=in_attesa|approvato|rifiutato)
//	POST /rest/admin/utenti/{id}/approva | rifiuta | revoca | riattiva | credenziali
//	PUT  /rest/admin/utenti/{id}/accesso   strumenti approvati e tier
//	GET  /rest/admin/client           utenze tecniche
//	POST /rest/admin/client/{id}/approva | rifiuta | revoca | riattiva
//	GET  /rest/admin/tier             i tier con il limite giornaliero
//	GET  /rest/admin/registro         il registro delle chiamate
//
// Le rotte /rest/admin richiedono lo scope admin.
package amministrazione

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"quintaedizione.api/internal/notifiche"
	"quintaedizione.api/internal/oauth2"
	"quintaedizione.api/internal/utenti"
)

// Handler raccoglie ciò che serve agli endpoint.
type Handler struct {
	utenti      utenti.UserStore
	client      oauth2.ClientStore
	registro    *oauth2.AuditLogger
	mailer      notifiche.Mailer
	notificaA   string
	db          *sql.DB
	indirizzoUI string // dove si accede (per le email), es. lo Studio
}

func NewHandler(us utenti.UserStore, cs oauth2.ClientStore, registro *oauth2.AuditLogger, mailer notifiche.Mailer,
	notificaA string, db *sql.DB, indirizzoUI string) *Handler {
	return &Handler{utenti: us, client: cs, registro: registro, mailer: mailer, notificaA: notificaA, db: db, indirizzoUI: indirizzoUI}
}

// RegistraPubbliche registra le rotte senza autenticazione: POST
// /auth/registrati, la richiesta di registrazione di un'utenza tecnica (o di
// un utente senza strumenti), per chi integra un'applicazione. Era in
// internal/webauth, tolto con la webui (fase 7).
func (h *Handler) RegistraPubbliche(r *mux.Router) {
	r.HandleFunc("/auth/registrati", h.registrazionePubblica).Methods(http.MethodPost)
}

func (h *Handler) registrazionePubblica(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Tipo  string `json:"tipo"` // "client" (predefinito) o "utente"
		Email string `json:"email"`
		Nome  string `json:"nome"`
	}
	if !leggi(w, r, &req) {
		return
	}
	req.Email, req.Nome = strings.TrimSpace(req.Email), strings.TrimSpace(req.Nome)
	if req.Email == "" || req.Nome == "" {
		errore(w, http.StatusBadRequest, "email e nome sono obbligatori")
		return
	}
	var id string
	var err error
	switch req.Tipo {
	case "utente":
		id, err = h.utenti.RegisterUser(r.Context(), req.Email, req.Nome)
		if errors.Is(err, utenti.ErrEmailGiaRegistrata) {
			errore(w, http.StatusConflict, "email già registrata")
			return
		}
	case "client", "":
		req.Tipo = "client"
		id, err = h.client.RegisterClient(r.Context(), req.Email, req.Nome)
		if errors.Is(err, oauth2.ErrEmailGiaRegistrata) {
			errore(w, http.StatusConflict, "email già registrata")
			return
		}
	default:
		errore(w, http.StatusBadRequest, `tipo deve essere "client" o "utente"`)
		return
	}
	if err != nil {
		errore(w, http.StatusInternalServerError, "errore durante la registrazione")
		return
	}
	if h.mailer != nil {
		if h.notificaA != "" {
			notifiche.InviaAsync(h.mailer, h.notificaA, "Nuova richiesta di registrazione — "+req.Nome,
				fmt.Sprintf("Nuova richiesta di registrazione (%s):\nID: %s\nEmail: %s\nNome: %s\n\nApprova o rifiuta dallo strumento Amministrazione dello Studio.", req.Tipo, id, req.Email, req.Nome))
		}
		notifiche.InviaAsync(h.mailer, req.Email, "Richiesta di registrazione ricevuta",
			"Ciao "+req.Nome+",\n\nla tua richiesta di registrazione è stata ricevuta ed è in attesa di approvazione. Riceverai una nuova email con le credenziali non appena approvata.")
	}
	scrivi(w, http.StatusCreated, map[string]string{"id": id,
		"messaggio": "Richiesta ricevuta, in attesa di approvazione da parte di un amministratore. Le credenziali verranno inviate via email dopo l'approvazione."})
}

// RegisterRoutes registra le rotte sul subrouter /rest (già autenticato).
func (h *Handler) RegisterRoutes(r *mux.Router) {
	r.HandleFunc("/io", h.io).Methods(http.MethodGet)
	r.HandleFunc("/io/password", h.cambiaPassword).Methods(http.MethodPost)
	r.Handle("/registrazioni", oauth2.RequireScope(oauth2.ScopePrimaParte)(http.HandlerFunc(h.registrazione))).Methods(http.MethodPost)

	adm := r.PathPrefix("/admin").Subrouter()
	adm.Use(oauth2.RequireScope("admin"))
	adm.HandleFunc("/utenti", h.elencoUtenti).Methods(http.MethodGet)
	adm.HandleFunc("/utenti/{id}/approva", h.approvaUtente).Methods(http.MethodPost)
	adm.HandleFunc("/utenti/{id}/rifiuta", h.azioneUtente("rifiuta")).Methods(http.MethodPost)
	adm.HandleFunc("/utenti/{id}/revoca", h.azioneUtente("revoca")).Methods(http.MethodPost)
	adm.HandleFunc("/utenti/{id}/riattiva", h.azioneUtente("riattiva")).Methods(http.MethodPost)
	adm.HandleFunc("/utenti/{id}/credenziali", h.credenzialiUtente).Methods(http.MethodPost)
	adm.HandleFunc("/utenti/{id}/accesso", h.accessoUtente).Methods(http.MethodPut)
	adm.HandleFunc("/client", h.elencoClient).Methods(http.MethodGet)
	adm.HandleFunc("/client/{id}/approva", h.approvaClient).Methods(http.MethodPost)
	adm.HandleFunc("/client/{id}/rifiuta", h.azioneClient("rifiuta")).Methods(http.MethodPost)
	adm.HandleFunc("/client/{id}/revoca", h.azioneClient("revoca")).Methods(http.MethodPost)
	adm.HandleFunc("/client/{id}/riattiva", h.azioneClient("riattiva")).Methods(http.MethodPost)
	adm.HandleFunc("/tier", h.elencoTier).Methods(http.MethodGet)
	adm.HandleFunc("/registro", h.elencoRegistro).Methods(http.MethodGet)
}

// --- forme delle risposte -----------------------------------------------------------

type utenteJSON struct {
	ID                     string   `json:"id"`
	Email                  string   `json:"email"`
	Nome                   string   `json:"nome"`
	Tier                   string   `json:"tier"`
	Scopes                 []string `json:"scopes"`
	Attivo                 bool     `json:"attivo"`
	StatoRegistrazione     string   `json:"stato-registrazione"`
	RichiedeCambioPassword bool     `json:"richiede-cambio-password"`
	PasswordScadeIl        *string  `json:"password-scade-il,omitempty"`
	StrumentiRichiesti     []string `json:"strumenti-richiesti"`
	StrumentiApprovati     []string `json:"strumenti-approvati"`
}

func perJSON(u *utenti.Utente) utenteJSON {
	j := utenteJSON{ID: u.ID, Email: u.Email, Nome: u.Nome, Tier: u.Tier, Scopes: nonNullo(u.Scopes), Attivo: u.Attivo,
		StatoRegistrazione: u.StatoRegistrazione, RichiedeCambioPassword: u.RichiedeCambioPassword,
		StrumentiRichiesti: nonNullo(u.StrumentiRichiesti), StrumentiApprovati: nonNullo(u.StrumentiApprovati)}
	if !u.PasswordScadeIl.IsZero() {
		s := u.PasswordScadeIl.UTC().Format(time.RFC3339)
		j.PasswordScadeIl = &s
	}
	return j
}

type clientJSON struct {
	ID                 string   `json:"id"`
	Nome               string   `json:"nome"`
	Email              string   `json:"email"`
	Descrizione        string   `json:"descrizione"`
	Scopes             []string `json:"scopes"`
	Tier               string   `json:"tier"`
	Attivo             bool     `json:"attivo"`
	StatoRegistrazione string   `json:"stato-registrazione"`
}

func clientPerJSON(c *oauth2.Client) clientJSON {
	return clientJSON{ID: c.ID, Nome: c.Nome, Email: c.Email, Descrizione: c.Descrizione, Scopes: nonNullo(c.Scopes),
		Tier: c.Tier, Attivo: c.Attivo, StatoRegistrazione: c.StatoRegistrazione}
}

func nonNullo(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// --- /io ------------------------------------------------------------------------------

func (h *Handler) io(w http.ResponseWriter, r *http.Request) {
	claims := oauth2.GetClaims(r)
	if claims == nil {
		errore(w, http.StatusUnauthorized, "token mancante")
		return
	}
	switch claims.OwnerType {
	case "utente":
		u, err := h.utenti.FindByID(r.Context(), claims.OwnerID)
		if err != nil {
			errore(w, http.StatusInternalServerError, "errore interno")
			return
		}
		if u == nil {
			errore(w, http.StatusNotFound, "utente non trovato")
			return
		}
		scrivi(w, http.StatusOK, map[string]any{"tipo": "utente", "utente": perJSON(u)})
	default:
		c, err := h.client.FindByIDAny(r.Context(), claims.OwnerID)
		if err != nil {
			errore(w, http.StatusInternalServerError, "errore interno")
			return
		}
		if c == nil {
			errore(w, http.StatusNotFound, "client non trovato")
			return
		}
		scrivi(w, http.StatusOK, map[string]any{"tipo": "client", "client": clientPerJSON(c)})
	}
}

// lunghezzaMinimaPassword: la password scelta dall'utente
const lunghezzaMinimaPassword = 10

func (h *Handler) cambiaPassword(w http.ResponseWriter, r *http.Request) {
	claims := oauth2.GetClaims(r)
	if claims == nil || claims.OwnerType != "utente" {
		errore(w, http.StatusForbidden, "solo un utente può cambiare la propria password")
		return
	}
	var req struct {
		Attuale string `json:"attuale"`
		Nuova   string `json:"nuova"`
	}
	if !leggi(w, r, &req) {
		return
	}
	if len([]rune(req.Nuova)) < lunghezzaMinimaPassword {
		errore(w, http.StatusBadRequest, fmt.Sprintf("la nuova password deve avere almeno %d caratteri", lunghezzaMinimaPassword))
		return
	}
	if req.Nuova == req.Attuale {
		errore(w, http.StatusBadRequest, "la nuova password deve essere diversa da quella attuale")
		return
	}
	u, err := h.utenti.FindByID(r.Context(), claims.OwnerID)
	if err != nil || u == nil {
		errore(w, http.StatusInternalServerError, "errore interno")
		return
	}
	if !h.utenti.ValidatePassword(u, req.Attuale) {
		errore(w, http.StatusBadRequest, "la password attuale non è giusta")
		return
	}
	if err := h.utenti.CambiaPassword(r.Context(), u.ID, req.Nuova); err != nil {
		errore(w, http.StatusInternalServerError, "errore nel cambio della password")
		return
	}
	u, _ = h.utenti.FindByID(r.Context(), u.ID)
	scrivi(w, http.StatusOK, map[string]any{"messaggio": "Password cambiata", "utente": perJSON(u)})
}

// --- registrazione dallo Studio --------------------------------------------------------

var reStrumento = regexp.MustCompile(`^[a-z0-9-]{1,32}$`)

func strumentiValidi(s []string) ([]string, error) {
	if len(s) > 50 {
		return nil, errors.New("al più 50 strumenti")
	}
	out := []string{}
	visti := map[string]bool{}
	for _, x := range s {
		x = strings.TrimSpace(x)
		if !reStrumento.MatchString(x) {
			return nil, fmt.Errorf("strumento non valido: %q (lettere minuscole, cifre e trattini)", x)
		}
		if !visti[x] {
			visti[x] = true
			out = append(out, x)
		}
	}
	return out, nil
}

func (h *Handler) registrazione(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email     string   `json:"email"`
		Nome      string   `json:"nome"`
		Strumenti []string `json:"strumenti"`
	}
	if !leggi(w, r, &req) {
		return
	}
	req.Email, req.Nome = strings.TrimSpace(req.Email), strings.TrimSpace(req.Nome)
	if req.Email == "" || req.Nome == "" || !strings.Contains(req.Email, "@") {
		errore(w, http.StatusBadRequest, "email e nome sono obbligatori")
		return
	}
	strumenti, err := strumentiValidi(req.Strumenti)
	if err != nil {
		errore(w, http.StatusBadRequest, err.Error())
		return
	}
	if len(strumenti) == 0 {
		errore(w, http.StatusBadRequest, "scegli almeno uno strumento")
		return
	}
	id, err := h.utenti.RegisterUser(r.Context(), req.Email, req.Nome)
	if errors.Is(err, utenti.ErrEmailGiaRegistrata) {
		errore(w, http.StatusConflict, "email già registrata")
		return
	}
	if err != nil {
		errore(w, http.StatusInternalServerError, "errore durante la registrazione")
		return
	}
	if err := h.utenti.ImpostaStrumentiRichiesti(r.Context(), id, strumenti); err != nil {
		errore(w, http.StatusInternalServerError, "errore durante la registrazione")
		return
	}
	if h.mailer != nil {
		if h.notificaA != "" {
			notifiche.InviaAsync(h.mailer, h.notificaA, "Nuova richiesta di registrazione — "+req.Nome,
				fmt.Sprintf("Nuova richiesta di registrazione:\nEmail: %s\nNome: %s\nStrumenti: %s\n\nApprova o rifiuta dallo strumento Amministrazione dello Studio.",
					req.Email, req.Nome, strings.Join(strumenti, ", ")))
		}
		notifiche.InviaAsync(h.mailer, req.Email, "Richiesta di registrazione ricevuta",
			"Ciao "+req.Nome+",\n\nla tua richiesta è stata ricevuta ed è in attesa di approvazione. Riceverai un'email con la password provvisoria quando sarà approvata.")
	}
	scrivi(w, http.StatusCreated, map[string]any{"id": id,
		"messaggio": "Richiesta ricevuta: un amministratore la deve approvare. La password provvisoria arriverà per email."})
}

// --- amministrazione: utenti ------------------------------------------------------------

func (h *Handler) elencoUtenti(w http.ResponseWriter, r *http.Request) {
	tutti, err := h.utenti.ListAll(r.Context())
	if err != nil {
		errore(w, http.StatusInternalServerError, "errore interno")
		return
	}
	stato := r.URL.Query().Get("stato")
	out := []utenteJSON{}
	for i := range tutti {
		if stato == "" || tutti[i].StatoRegistrazione == stato {
			out = append(out, perJSON(&tutti[i]))
		}
	}
	scrivi(w, http.StatusOK, map[string]any{"utenti": out})
}

// richiestaAccesso: gli strumenti approvati e il tier (facoltativi)
type richiestaAccesso struct {
	Strumenti *[]string `json:"strumenti"`
	Tier      string    `json:"tier"`
}

// controllaAccesso valida strumenti e tier; restituisce gli strumenti (nil = non indicati)
func (h *Handler) controllaAccesso(r *http.Request, req richiestaAccesso) ([]string, error) {
	var strumenti []string
	if req.Strumenti != nil {
		s, err := strumentiValidi(*req.Strumenti)
		if err != nil {
			return nil, err
		}
		strumenti = s
	}
	if req.Tier != "" {
		var esiste bool
		if err := h.db.QueryRowContext(r.Context(), `SELECT EXISTS(SELECT 1 FROM oauth2_tiers WHERE nome = $1)`, req.Tier).Scan(&esiste); err != nil {
			return nil, errors.New("errore interno")
		}
		if !esiste {
			return nil, fmt.Errorf("tier sconosciuto: %q", req.Tier)
		}
	}
	return strumenti, nil
}

func (h *Handler) approvaUtente(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var req richiestaAccesso
	if r.ContentLength > 0 && !leggi(w, r, &req) {
		return
	}
	u, err := h.utenti.FindByID(r.Context(), id)
	if err != nil {
		errore(w, http.StatusInternalServerError, "errore interno")
		return
	}
	if u == nil {
		errore(w, http.StatusNotFound, "utente non trovato")
		return
	}
	strumenti, err := h.controllaAccesso(r, req)
	if err != nil {
		errore(w, http.StatusBadRequest, err.Error())
		return
	}
	// senza indicazioni si approvano gli strumenti chiesti
	if req.Strumenti == nil {
		strumenti = u.StrumentiRichiesti
	}
	password, err := h.utenti.ApproveUser(r.Context(), id)
	if err != nil {
		errore(w, http.StatusInternalServerError, "errore nell'approvazione")
		return
	}
	if err := h.utenti.ImpostaAccesso(r.Context(), id, strumenti, req.Tier); err != nil {
		errore(w, http.StatusInternalServerError, "errore nell'approvazione")
		return
	}
	inviata := h.invia(u.Email, "Registrazione approvata", fmt.Sprintf(
		"Ciao %s,\n\nla tua registrazione è stata approvata.\n\nEmail: %s\nPassword provvisoria (valida un'ora, da cambiare al primo accesso): %s\n\nAccedi%s.",
		u.Nome, u.Email, password, h.dove()))
	u, _ = h.utenti.FindByID(r.Context(), id)
	scrivi(w, http.StatusOK, map[string]any{"utente": perJSON(u), "password-provvisoria": password, "email-inviata": inviata})
}

func (h *Handler) credenzialiUtente(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	u, err := h.utenti.FindByID(r.Context(), id)
	if err != nil || u == nil {
		errore(w, http.StatusNotFound, "utente non trovato")
		return
	}
	password, err := h.utenti.RigeneraCredenziali(r.Context(), id)
	if errors.Is(err, utenti.ErrNonTrovato) {
		errore(w, http.StatusConflict, "l'utente non è approvato")
		return
	}
	if err != nil {
		errore(w, http.StatusInternalServerError, "errore nella rigenerazione delle credenziali")
		return
	}
	inviata := h.invia(u.Email, "Nuove credenziali di accesso", fmt.Sprintf(
		"Ciao %s,\n\nsono state generate nuove credenziali temporanee.\n\nEmail: %s\nPassword provvisoria (valida un'ora, da cambiare al primo accesso): %s\n\nAccedi%s.",
		u.Nome, u.Email, password, h.dove()))
	u, _ = h.utenti.FindByID(r.Context(), id)
	scrivi(w, http.StatusOK, map[string]any{"utente": perJSON(u), "password-provvisoria": password, "email-inviata": inviata})
}

func (h *Handler) accessoUtente(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var req richiestaAccesso
	if !leggi(w, r, &req) {
		return
	}
	u, err := h.utenti.FindByID(r.Context(), id)
	if err != nil || u == nil {
		errore(w, http.StatusNotFound, "utente non trovato")
		return
	}
	strumenti, err := h.controllaAccesso(r, req)
	if err != nil {
		errore(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.Strumenti == nil {
		strumenti = u.StrumentiApprovati
	}
	if err := h.utenti.ImpostaAccesso(r.Context(), id, strumenti, req.Tier); err != nil {
		errore(w, http.StatusInternalServerError, "errore nell'aggiornamento")
		return
	}
	u, _ = h.utenti.FindByID(r.Context(), id)
	scrivi(w, http.StatusOK, map[string]any{"utente": perJSON(u)})
}

func (h *Handler) azioneUtente(azione string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := mux.Vars(r)["id"]
		u, err := h.utenti.FindByID(r.Context(), id)
		if err != nil || u == nil {
			errore(w, http.StatusNotFound, "utente non trovato")
			return
		}
		switch azione {
		case "rifiuta":
			err = h.utenti.RejectUser(r.Context(), id)
			if err == nil {
				h.invia(u.Email, "Richiesta di registrazione rifiutata", "Ciao "+u.Nome+",\n\nla tua richiesta di registrazione non è stata approvata.")
			}
		case "revoca":
			err = h.utenti.RevokeUser(r.Context(), id)
		case "riattiva":
			err = h.utenti.ReactivateUser(r.Context(), id)
		}
		if errors.Is(err, utenti.ErrNonTrovato) {
			errore(w, http.StatusConflict, "azione non possibile nello stato attuale dell'utente")
			return
		}
		if err != nil {
			errore(w, http.StatusInternalServerError, "errore interno")
			return
		}
		u, _ = h.utenti.FindByID(r.Context(), id)
		scrivi(w, http.StatusOK, map[string]any{"utente": perJSON(u)})
	}
}

// --- amministrazione: utenze tecniche ----------------------------------------------------

func (h *Handler) elencoClient(w http.ResponseWriter, r *http.Request) {
	tutti, err := h.client.ListAll(r.Context())
	if err != nil {
		errore(w, http.StatusInternalServerError, "errore interno")
		return
	}
	out := []clientJSON{}
	for i := range tutti {
		out = append(out, clientPerJSON(&tutti[i]))
	}
	scrivi(w, http.StatusOK, map[string]any{"client": out})
}

func (h *Handler) approvaClient(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	c, err := h.client.FindByIDAny(r.Context(), id)
	if err != nil || c == nil {
		errore(w, http.StatusNotFound, "client non trovato")
		return
	}
	segreto, err := h.client.ApproveClient(r.Context(), id)
	if err != nil {
		errore(w, http.StatusInternalServerError, "errore nell'approvazione")
		return
	}
	inviata := h.invia(c.Email, "Registrazione approvata", fmt.Sprintf(
		"Ciao %s,\n\nla tua registrazione è stata approvata.\n\nclient_id: %s\nclient_secret: %s\n\nConservali: il client_secret non è più recuperabile.", c.Nome, id, segreto))
	c, _ = h.client.FindByIDAny(r.Context(), id)
	scrivi(w, http.StatusOK, map[string]any{"client": clientPerJSON(c), "client-secret": segreto, "email-inviata": inviata})
}

func (h *Handler) azioneClient(azione string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := mux.Vars(r)["id"]
		c, err := h.client.FindByIDAny(r.Context(), id)
		if err != nil || c == nil {
			errore(w, http.StatusNotFound, "client non trovato")
			return
		}
		// l'utenza con cui si chiama non si revoca da sola
		if claims := oauth2.GetClaims(r); azione == "revoca" && claims != nil && claims.OwnerType == "client" && claims.OwnerID == id {
			errore(w, http.StatusConflict, "non si può revocare l'utenza con cui si sta chiamando")
			return
		}
		switch azione {
		case "rifiuta":
			err = h.client.RejectClient(r.Context(), id)
			if err == nil {
				h.invia(c.Email, "Richiesta di registrazione rifiutata", "Ciao "+c.Nome+",\n\nla tua richiesta di registrazione non è stata approvata.")
			}
		case "revoca":
			err = h.client.RevokeClient(r.Context(), id)
		case "riattiva":
			err = h.client.ReactivateClient(r.Context(), id)
		}
		if errors.Is(err, oauth2.ErrNonTrovato) {
			errore(w, http.StatusConflict, "azione non possibile nello stato attuale del client")
			return
		}
		if err != nil {
			errore(w, http.StatusInternalServerError, "errore interno")
			return
		}
		c, _ = h.client.FindByIDAny(r.Context(), id)
		scrivi(w, http.StatusOK, map[string]any{"client": clientPerJSON(c)})
	}
}

// --- tier e registro ----------------------------------------------------------------------

func (h *Handler) elencoTier(w http.ResponseWriter, r *http.Request) {
	rows, err := h.db.QueryContext(r.Context(), `SELECT nome, limite_giornaliero FROM oauth2_tiers ORDER BY limite_giornaliero NULLS LAST, nome`)
	if err != nil {
		errore(w, http.StatusInternalServerError, "errore interno")
		return
	}
	defer rows.Close()
	type tier struct {
		Nome   string `json:"nome"`
		Limite *int   `json:"limite-giornaliero"`
	}
	out := []tier{}
	for rows.Next() {
		var t tier
		var lim sql.NullInt32
		if err := rows.Scan(&t.Nome, &lim); err != nil {
			errore(w, http.StatusInternalServerError, "errore interno")
			return
		}
		if lim.Valid {
			v := int(lim.Int32)
			t.Limite = &v
		}
		out = append(out, t)
	}
	scrivi(w, http.StatusOK, map[string]any{"tier": out})
}

func (h *Handler) elencoRegistro(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limite := 100
	if v, err := strconv.Atoi(q.Get("$limit")); err == nil && v > 0 && v <= 1000 {
		limite = v
	}
	tipo := q.Get("tipo")
	if tipo != "" && tipo != "utente" && tipo != "client" {
		errore(w, http.StatusBadRequest, `tipo deve essere "utente" o "client"`)
		return
	}
	voci, err := h.registro.Find(r.Context(), tipo, q.Get("id"), limite)
	if err != nil {
		errore(w, http.StatusInternalServerError, "errore interno")
		return
	}
	type voce struct {
		Tipo           string `json:"tipo"`
		ID             string `json:"id"`
		Identificativo string `json:"identificativo"`
		Metodo         string `json:"metodo"`
		Endpoint       string `json:"endpoint"`
		Stato          int    `json:"stato"`
		Quando         string `json:"quando"`
	}
	out := []voce{}
	for _, v := range voci {
		out = append(out, voce{Tipo: v.OwnerType, ID: v.OwnerID, Identificativo: v.Identificativo, Metodo: v.Metodo,
			Endpoint: v.Endpoint, Stato: v.StatusCode, Quando: v.CreatoIl.UTC().Format(time.RFC3339)})
	}
	scrivi(w, http.StatusOK, map[string]any{"voci": out})
}

// --- aiuti ----------------------------------------------------------------------------------

func (h *Handler) invia(a, oggetto, corpo string) bool {
	if h.mailer == nil || a == "" {
		return false
	}
	notifiche.InviaAsync(h.mailer, a, oggetto, corpo)
	return true
}

func (h *Handler) dove() string {
	if h.indirizzoUI == "" {
		return ""
	}
	return " su " + h.indirizzoUI
}

func leggi(w http.ResponseWriter, r *http.Request, v any) bool {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16))
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		errore(w, http.StatusBadRequest, "JSON non valido: "+strings.TrimPrefix(err.Error(), "json: "))
		return false
	}
	return true
}

func scrivi(w http.ResponseWriter, stato int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(stato)
	json.NewEncoder(w).Encode(v)
}

func errore(w http.ResponseWriter, stato int, messaggio string) {
	scrivi(w, stato, map[string]string{"errore": messaggio})
}
