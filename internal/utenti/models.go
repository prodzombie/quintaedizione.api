package utenti

import (
	"context"
	"errors"
	"time"
)

// ErrEmailGiaRegistrata è restituito da RegisterUser quando l'email è già
// associata a un utente (in qualsiasi stato di registrazione).
var ErrEmailGiaRegistrata = errors.New("email già registrata")

// ErrNonTrovato è restituito dalle azioni admin quando l'id non corrisponde
// a nessun utente.
var ErrNonTrovato = errors.New("utente non trovato")

// Utente rappresenta una persona fisica (login email+password), distinta
// dai client OAuth2 M2M (applicazioni, internal/oauth2) — stesso schema di
// approvazione/tier/quota/sessione, canale di autenticazione diverso.
type Utente struct {
	ID                 string
	Email              string
	PasswordHash       string // vuoto finché non approvato
	Nome               string
	Tier               string
	Scopes             []string
	Attivo             bool
	StatoRegistrazione string

	// Ciclo di vita della password (solo utenti fisici, non i client M2M —
	// vedi commento sulla tabella in db/migrations/srd_tables_migration).
	PasswordScadeIl           time.Time
	RichiedeCambioPassword    bool
	PromemoriaScadenzaInviato bool

	// Strumenti dello Studio (fase 6): quelli chiesti in registrazione e
	// quelli approvati dall'admin (id dello Studio, es. "forme", "schede")
	StrumentiRichiesti []string
	StrumentiApprovati []string
}

// UserStore gestisce gli utenti fisici nel DB.
type UserStore interface {
	// FindByEmail cerca un utente attivo (per il login) — gli utenti non
	// ancora approvati o revocati non vengono restituiti.
	FindByEmail(ctx context.Context, email string) (*Utente, error)
	// FindByID cerca un utente in qualsiasi stato (per le azioni admin).
	FindByID(ctx context.Context, id string) (*Utente, error)
	ValidatePassword(u *Utente, password string) bool

	// RegisterUser crea una richiesta di registrazione (stato_registrazione
	// = in_attesa, nessuna password generata). Restituisce
	// ErrEmailGiaRegistrata se l'email è già in uso.
	RegisterUser(ctx context.Context, email, nome string) (id string, err error)
	// ApproveUser genera una password provvisoria e attiva l'utente,
	// restituendola in chiaro SOLO qui (da inviare via email, non più
	// recuperabile). La password provvisoria scade dopo 1h se non usata
	// per completare il cambio password (vedi CambiaPassword).
	ApproveUser(ctx context.Context, id string) (password string, err error)
	// RigeneraCredenziali genera una nuova password provvisoria per un
	// utente già approvato (es. la precedente è scaduta senza essere mai
	// usata) — stessa logica/scadenza di ApproveUser, restituita in chiaro
	// SOLO qui.
	RigeneraCredenziali(ctx context.Context, id string) (password string, err error)
	// CambiaPassword imposta la password scelta dall'utente (bcrypt),
	// chiude il ciclo "richiede cambio password" e sposta la scadenza a
	// 6 mesi da ora.
	CambiaPassword(ctx context.Context, id, nuovaPassword string) error
	// ListInScadenzaPassword restituisce gli utenti attivi con una password
	// propria (non temporanea) in scadenza entro la finestra data, a cui
	// non è già stato inviato il promemoria per il ciclo corrente.
	ListInScadenzaPassword(ctx context.Context, entro time.Duration) ([]Utente, error)
	MarcaPromemoriaInviato(ctx context.Context, id string) error
	// BootstrapAdmin crea un utente admin (scope "admin", stato_registrazione
	// = approvato, password già impostata — non temporanea) solo se non ne
	// esiste ancora nessuno: idempotente, pensata per essere chiamata ad
	// ogni avvio del server senza creare admin duplicati. Se email è già in
	// uso da un altro account restituisce ErrEmailGiaRegistrata (non
	// bloccante per il chiamante: nessun admin da creare da zero, non un
	// errore fatale).
	BootstrapAdmin(ctx context.Context, email, password, nome string) error
	// ImpostaStrumentiRichiesti conserva gli strumenti chiesti in registrazione.
	ImpostaStrumentiRichiesti(ctx context.Context, id string, strumenti []string) error
	// ImpostaAccesso fissa gli strumenti approvati e, se tier non è vuoto, il
	// tier (che decide la quota giornaliera di chiamate).
	ImpostaAccesso(ctx context.Context, id string, strumentiApprovati []string, tier string) error
	RejectUser(ctx context.Context, id string) error
	RevokeUser(ctx context.Context, id string) error
	ReactivateUser(ctx context.Context, id string) error
	ListPending(ctx context.Context) ([]Utente, error)
	ListAll(ctx context.Context) ([]Utente, error)
}
