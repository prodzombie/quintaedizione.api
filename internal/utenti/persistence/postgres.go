package persistence

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
	"quintaedizione.api/internal/utenti"
)

// durataPasswordTemporanea è la validità della password provvisoria
// generata all'approvazione (o rigenerata dall'admin): se l'utente non la
// usa per completare CambiaPassword entro questa finestra, il login viene
// rifiutato (vedi internal/oauth2, grant password).
const durataPasswordTemporanea = 1 * time.Hour

type postgresUserStore struct {
	db *sql.DB
}

func NewPostgresUserStore(db *sql.DB) utenti.UserStore {
	return &postgresUserStore{db: db}
}

const utenteColumns = `id, email, password_hash, nome, tier, scopes, attivo, stato_registrazione, password_scade_il, richiede_cambio_password, promemoria_scadenza_inviato, strumenti_richiesti, strumenti_approvati`

func scanUtente(row interface{ Scan(...interface{}) error }) (*utenti.Utente, error) {
	var u utenti.Utente
	var scopes, richiesti, approvati []string
	var passwordHash sql.NullString
	var passwordScadeIl sql.NullTime

	err := row.Scan(&u.ID, &u.Email, &passwordHash, &u.Nome, &u.Tier, (*pqStringArray)(&scopes), &u.Attivo, &u.StatoRegistrazione,
		&passwordScadeIl, &u.RichiedeCambioPassword, &u.PromemoriaScadenzaInviato,
		(*pqStringArray)(&richiesti), (*pqStringArray)(&approvati))
	if err != nil {
		return nil, err
	}
	u.PasswordHash = passwordHash.String
	u.Scopes = scopes
	u.PasswordScadeIl = passwordScadeIl.Time
	u.StrumentiRichiesti, u.StrumentiApprovati = richiesti, approvati
	return &u, nil
}

// ImpostaStrumentiRichiesti conserva gli strumenti chiesti in registrazione.
func (s *postgresUserStore) ImpostaStrumentiRichiesti(ctx context.Context, id string, strumenti []string) error {
	if strumenti == nil {
		strumenti = []string{}
	}
	res, err := s.db.ExecContext(ctx, `UPDATE utenti SET strumenti_richiesti = $2 WHERE id = $1`, id, pq.Array(strumenti))
	if err != nil {
		return fmt.Errorf("ImpostaStrumentiRichiesti: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return utenti.ErrNonTrovato
	}
	return nil
}

// ImpostaAccesso fissa gli strumenti approvati e, se non è vuoto, il tier.
func (s *postgresUserStore) ImpostaAccesso(ctx context.Context, id string, approvati []string, tier string) error {
	if approvati == nil {
		approvati = []string{}
	}
	res, err := s.db.ExecContext(ctx, `
		UPDATE utenti SET strumenti_approvati = $2, tier = CASE WHEN $3 = '' THEN tier ELSE $3 END
		WHERE id = $1`, id, pq.Array(approvati), tier)
	if err != nil {
		return fmt.Errorf("ImpostaAccesso: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return utenti.ErrNonTrovato
	}
	return nil
}

func (s *postgresUserStore) FindByEmail(ctx context.Context, email string) (*utenti.Utente, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT `+utenteColumns+` FROM utenti WHERE lower(email) = lower($1) AND attivo = true`, email)
	u, err := scanUtente(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("FindByEmail: %w", err)
	}
	return u, nil
}

func (s *postgresUserStore) FindByID(ctx context.Context, id string) (*utenti.Utente, error) {
	row := s.db.QueryRowContext(ctx, `SELECT `+utenteColumns+` FROM utenti WHERE id = $1`, id)
	u, err := scanUtente(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("FindByID: %w", err)
	}
	return u, nil
}

func (s *postgresUserStore) ValidatePassword(u *utenti.Utente, password string) bool {
	if u.PasswordHash == "" {
		return false
	}
	return bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)) == nil
}

func (s *postgresUserStore) RegisterUser(ctx context.Context, email, nome string) (string, error) {
	var esiste bool
	err := s.db.QueryRowContext(ctx,
		`SELECT EXISTS(SELECT 1 FROM utenti WHERE lower(email) = lower($1))`, email,
	).Scan(&esiste)
	if err != nil {
		return "", fmt.Errorf("RegisterUser check email: %w", err)
	}
	if esiste {
		return "", utenti.ErrEmailGiaRegistrata
	}

	id, err := randomHex("utn_", 12)
	if err != nil {
		return "", fmt.Errorf("RegisterUser id: %w", err)
	}

	_, err = s.db.ExecContext(ctx, `
		INSERT INTO utenti (id, email, nome, scopes, attivo, stato_registrazione)
		VALUES ($1, $2, $3, $4, false, 'in_attesa')
	`, id, email, nome, pq.Array([]string{}))
	if err != nil {
		return "", fmt.Errorf("RegisterUser insert: %w", err)
	}

	return id, nil
}

func (s *postgresUserStore) ApproveUser(ctx context.Context, id string) (string, error) {
	password, err := randomHex("", 12)
	if err != nil {
		return "", fmt.Errorf("ApproveUser password: %w", err)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("ApproveUser hash: %w", err)
	}

	res, err := s.db.ExecContext(ctx, `
		UPDATE utenti SET password_hash = $2, attivo = true, stato_registrazione = 'approvato',
			password_scade_il = $3, richiede_cambio_password = true, promemoria_scadenza_inviato = false
		WHERE id = $1
	`, id, string(hash), time.Now().UTC().Add(durataPasswordTemporanea))
	if err != nil {
		return "", fmt.Errorf("ApproveUser: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return "", utenti.ErrNonTrovato
	}

	return password, nil
}

// RigeneraCredenziali genera una nuova password provvisoria per un utente
// già approvato — stessa logica/scadenza di ApproveUser, per il caso in cui
// la precedente sia scaduta senza mai essere stata usata (nessun altro modo
// per l'utente di sbloccarsi da solo).
func (s *postgresUserStore) RigeneraCredenziali(ctx context.Context, id string) (string, error) {
	password, err := randomHex("", 12)
	if err != nil {
		return "", fmt.Errorf("RigeneraCredenziali password: %w", err)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("RigeneraCredenziali hash: %w", err)
	}

	res, err := s.db.ExecContext(ctx, `
		UPDATE utenti SET password_hash = $2,
			password_scade_il = $3, richiede_cambio_password = true, promemoria_scadenza_inviato = false
		WHERE id = $1 AND stato_registrazione = 'approvato'
	`, id, string(hash), time.Now().UTC().Add(durataPasswordTemporanea))
	if err != nil {
		return "", fmt.Errorf("RigeneraCredenziali: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return "", utenti.ErrNonTrovato
	}

	return password, nil
}

func (s *postgresUserStore) CambiaPassword(ctx context.Context, id, nuovaPassword string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(nuovaPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("CambiaPassword hash: %w", err)
	}

	res, err := s.db.ExecContext(ctx, `
		UPDATE utenti SET password_hash = $2,
			richiede_cambio_password = false, promemoria_scadenza_inviato = false,
			password_scade_il = $3
		WHERE id = $1
	`, id, string(hash), time.Now().UTC().AddDate(0, 6, 0))
	if err != nil {
		return fmt.Errorf("CambiaPassword: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return utenti.ErrNonTrovato
	}
	return nil
}

// ListInScadenzaPassword restituisce gli utenti attivi con una password
// propria (non temporanea, richiede_cambio_password = false) in scadenza
// entro la finestra data, non ancora avvisati per il ciclo corrente.
func (s *postgresUserStore) ListInScadenzaPassword(ctx context.Context, entro time.Duration) ([]utenti.Utente, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+utenteColumns+` FROM utenti
		WHERE attivo = true AND richiede_cambio_password = false AND promemoria_scadenza_inviato = false
			AND password_scade_il IS NOT NULL
			AND password_scade_il > now() AND password_scade_il <= $1
		ORDER BY password_scade_il`, time.Now().UTC().Add(entro))
	if err != nil {
		return nil, fmt.Errorf("ListInScadenzaPassword: %w", err)
	}
	defer rows.Close()

	var result []utenti.Utente
	for rows.Next() {
		u, err := scanUtente(rows)
		if err != nil {
			return nil, fmt.Errorf("ListInScadenzaPassword scan: %w", err)
		}
		result = append(result, *u)
	}
	return result, nil
}

func (s *postgresUserStore) MarcaPromemoriaInviato(ctx context.Context, id string) error {
	if _, err := s.db.ExecContext(ctx,
		`UPDATE utenti SET promemoria_scadenza_inviato = true WHERE id = $1`, id); err != nil {
		return fmt.Errorf("MarcaPromemoriaInviato: %w", err)
	}
	return nil
}

// BootstrapAdmin crea un utente admin (già approvato, password già
// impostata — non temporanea, valida 6 mesi come una password scelta
// normalmente) solo se non ne esiste ancora nessuno. Idempotente: se un
// admin esiste già non fa nulla, non lo sovrascrive.
func (s *postgresUserStore) BootstrapAdmin(ctx context.Context, email, password, nome string) error {
	var esisteAdmin bool
	if err := s.db.QueryRowContext(ctx,
		`SELECT EXISTS(SELECT 1 FROM utenti WHERE 'admin' = ANY(scopes))`,
	).Scan(&esisteAdmin); err != nil {
		return fmt.Errorf("BootstrapAdmin check esistente: %w", err)
	}
	if esisteAdmin {
		return nil
	}

	var emailUsata bool
	if err := s.db.QueryRowContext(ctx,
		`SELECT EXISTS(SELECT 1 FROM utenti WHERE lower(email) = lower($1))`, email,
	).Scan(&emailUsata); err != nil {
		return fmt.Errorf("BootstrapAdmin check email: %w", err)
	}
	if emailUsata {
		return utenti.ErrEmailGiaRegistrata
	}

	id, err := randomHex("utn_", 12)
	if err != nil {
		return fmt.Errorf("BootstrapAdmin id: %w", err)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("BootstrapAdmin hash: %w", err)
	}

	_, err = s.db.ExecContext(ctx, `
		INSERT INTO utenti (id, email, password_hash, nome, tier, scopes, stato_registrazione, attivo,
			richiede_cambio_password, password_scade_il)
		VALUES ($1, $2, $3, $4, 'admin', $5, 'approvato', true, false, $6)
	`, id, email, string(hash), nome, pq.Array([]string{"admin"}), time.Now().UTC().AddDate(0, 6, 0))
	if err != nil {
		return fmt.Errorf("BootstrapAdmin insert: %w", err)
	}
	return nil
}

func (s *postgresUserStore) RejectUser(ctx context.Context, id string) error {
	res, err := s.db.ExecContext(ctx,
		`UPDATE utenti SET stato_registrazione = 'rifiutato' WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("RejectUser: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return utenti.ErrNonTrovato
	}
	return nil
}

func (s *postgresUserStore) RevokeUser(ctx context.Context, id string) error {
	res, err := s.db.ExecContext(ctx, `UPDATE utenti SET attivo = false WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("RevokeUser: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return utenti.ErrNonTrovato
	}
	return nil
}

func (s *postgresUserStore) ReactivateUser(ctx context.Context, id string) error {
	res, err := s.db.ExecContext(ctx,
		`UPDATE utenti SET attivo = true WHERE id = $1 AND stato_registrazione = 'approvato'`, id)
	if err != nil {
		return fmt.Errorf("ReactivateUser: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return utenti.ErrNonTrovato
	}
	return nil
}

func (s *postgresUserStore) ListPending(ctx context.Context) ([]utenti.Utente, error) {
	return s.list(ctx, `WHERE stato_registrazione = 'in_attesa' ORDER BY created_at`)
}

func (s *postgresUserStore) ListAll(ctx context.Context) ([]utenti.Utente, error) {
	return s.list(ctx, `ORDER BY created_at DESC`)
}

func (s *postgresUserStore) list(ctx context.Context, whereOrderBy string) ([]utenti.Utente, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+utenteColumns+` FROM utenti `+whereOrderBy)
	if err != nil {
		return nil, fmt.Errorf("list: %w", err)
	}
	defer rows.Close()

	var result []utenti.Utente
	for rows.Next() {
		u, err := scanUtente(rows)
		if err != nil {
			return nil, fmt.Errorf("list scan: %w", err)
		}
		result = append(result, *u)
	}
	return result, nil
}

func randomHex(prefix string, n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return prefix + hex.EncodeToString(b), nil
}

// pqStringArray è un helper per leggere TEXT[] da PostgreSQL (stessa
// logica di internal/oauth2/store.go, duplicata qui per non introdurre una
// dipendenza incrociata tra i due package per così poco codice).
type pqStringArray []string

func (a *pqStringArray) Scan(value interface{}) error {
	if value == nil {
		*a = []string{}
		return nil
	}

	var str string
	switch v := value.(type) {
	case []byte:
		str = string(v)
	case string:
		str = v
	default:
		return fmt.Errorf("pqStringArray: tipo non supportato %T", value)
	}

	str = strings.TrimPrefix(str, "{")
	str = strings.TrimSuffix(str, "}")
	if str == "" {
		*a = []string{}
		return nil
	}

	*a = strings.Split(str, ",")
	return nil
}
