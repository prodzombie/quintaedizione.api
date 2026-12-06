package oauth2

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

// ErrEmailGiaRegistrata è restituito da RegisterClient quando l'email è già
// associata a un client (in qualsiasi stato di registrazione).
var ErrEmailGiaRegistrata = errors.New("email già registrata")

// ErrNonTrovato è restituito dalle azioni admin (approva/rifiuta/revoca/
// riattiva) quando l'id non corrisponde a nessun client.
var ErrNonTrovato = errors.New("client non trovato")

// Client rappresenta un OAuth2 client (applicazione M2M)
type Client struct {
	ID                string
	Secret            string // hash bcrypt, vuoto finché non approvato
	Descrizione       string
	Scopes            []string
	Attivo            bool
	Tier              string
	Email             string
	Nome              string
	StatoRegistrazione string
}

// ClientStore gestisce i client OAuth2 nel DB
type ClientStore interface {
	// FindByID cerca un client attivo (per l'autenticazione) — i client non
	// ancora approvati o revocati non vengono restituiti.
	FindByID(ctx context.Context, clientID string) (*Client, error)
	// FindByIDAny cerca un client in qualsiasi stato (per le azioni admin).
	FindByIDAny(ctx context.Context, clientID string) (*Client, error)
	ValidateSecret(client *Client, secret string) bool

	// RegisterClient crea una richiesta di registrazione (stato_registrazione
	// = in_attesa, nessun secret generato). Restituisce ErrEmailGiaRegistrata
	// se l'email è già in uso.
	RegisterClient(ctx context.Context, email, nome string) (id string, err error)
	// ApproveClient genera id/secret e attiva il client, restituendo il
	// secret in chiaro SOLO qui (da inviare via email, non più recuperabile).
	ApproveClient(ctx context.Context, clientID string) (secret string, err error)
	RejectClient(ctx context.Context, clientID string) error
	RevokeClient(ctx context.Context, clientID string) error
	ReactivateClient(ctx context.Context, clientID string) error
	ListPending(ctx context.Context) ([]Client, error)
	ListAll(ctx context.Context) ([]Client, error)
}

type postgresClientStore struct {
	db *sql.DB
}

func NewPostgresClientStore(db *sql.DB) ClientStore {
	return &postgresClientStore{db: db}
}

const clientColumns = `id, client_secret, descrizione, scopes, attivo, tier, email, nome, stato_registrazione`

func scanClient(row interface{ Scan(...interface{}) error }) (*Client, error) {
	var c Client
	var scopes []string
	var secret, descrizione, email, nome sql.NullString

	err := row.Scan(
		&c.ID, &secret, &descrizione, (*pqStringArray)(&scopes), &c.Attivo,
		&c.Tier, &email, &nome, &c.StatoRegistrazione,
	)
	if err != nil {
		return nil, err
	}
	c.Secret = secret.String
	c.Descrizione = descrizione.String
	c.Email = email.String
	c.Nome = nome.String
	c.Scopes = scopes
	return &c, nil
}

func (s *postgresClientStore) FindByID(ctx context.Context, clientID string) (*Client, error) {
	row := s.db.QueryRowContext(ctx, `SELECT `+clientColumns+` FROM oauth2_clients WHERE id = $1 AND attivo = true`, clientID)
	c, err := scanClient(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("FindByID: %w", err)
	}
	return c, nil
}

func (s *postgresClientStore) FindByIDAny(ctx context.Context, clientID string) (*Client, error) {
	row := s.db.QueryRowContext(ctx, `SELECT `+clientColumns+` FROM oauth2_clients WHERE id = $1`, clientID)
	c, err := scanClient(row)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("FindByIDAny: %w", err)
	}
	return c, nil
}

func (s *postgresClientStore) ValidateSecret(client *Client, secret string) bool {
	if client.Secret == "" {
		return false
	}
	err := bcrypt.CompareHashAndPassword([]byte(client.Secret), []byte(secret))
	return err == nil
}

func (s *postgresClientStore) RegisterClient(ctx context.Context, email, nome string) (string, error) {
	var esiste bool
	err := s.db.QueryRowContext(ctx,
		`SELECT EXISTS(SELECT 1 FROM oauth2_clients WHERE lower(email) = lower($1))`, email,
	).Scan(&esiste)
	if err != nil {
		return "", fmt.Errorf("RegisterClient check email: %w", err)
	}
	if esiste {
		return "", ErrEmailGiaRegistrata
	}

	id, err := randomHex("cli_", 12)
	if err != nil {
		return "", fmt.Errorf("RegisterClient id: %w", err)
	}

	_, err = s.db.ExecContext(ctx, `
		INSERT INTO oauth2_clients (id, descrizione, scopes, attivo, email, nome, stato_registrazione)
		VALUES ($1, $2, $3, false, $4, $5, 'in_attesa')
	`, id, nome, pq.Array([]string{"read:all"}), email, nome)
	if err != nil {
		return "", fmt.Errorf("RegisterClient insert: %w", err)
	}

	return id, nil
}

func (s *postgresClientStore) ApproveClient(ctx context.Context, clientID string) (string, error) {
	secret, err := randomHex("", 32)
	if err != nil {
		return "", fmt.Errorf("ApproveClient secret: %w", err)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(secret), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("ApproveClient hash: %w", err)
	}

	res, err := s.db.ExecContext(ctx, `
		UPDATE oauth2_clients
		SET client_secret = $2, attivo = true, stato_registrazione = 'approvato'
		WHERE id = $1
	`, clientID, string(hash))
	if err != nil {
		return "", fmt.Errorf("ApproveClient: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return "", ErrNonTrovato
	}

	return secret, nil
}

func (s *postgresClientStore) RejectClient(ctx context.Context, clientID string) error {
	res, err := s.db.ExecContext(ctx,
		`UPDATE oauth2_clients SET stato_registrazione = 'rifiutato' WHERE id = $1`, clientID)
	if err != nil {
		return fmt.Errorf("RejectClient: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNonTrovato
	}
	return nil
}

func (s *postgresClientStore) RevokeClient(ctx context.Context, clientID string) error {
	res, err := s.db.ExecContext(ctx, `UPDATE oauth2_clients SET attivo = false WHERE id = $1`, clientID)
	if err != nil {
		return fmt.Errorf("RevokeClient: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNonTrovato
	}
	return nil
}

func (s *postgresClientStore) ReactivateClient(ctx context.Context, clientID string) error {
	res, err := s.db.ExecContext(ctx,
		`UPDATE oauth2_clients SET attivo = true WHERE id = $1 AND stato_registrazione = 'approvato'`, clientID)
	if err != nil {
		return fmt.Errorf("ReactivateClient: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNonTrovato
	}
	return nil
}

func (s *postgresClientStore) ListPending(ctx context.Context) ([]Client, error) {
	return s.list(ctx, `WHERE stato_registrazione = 'in_attesa' ORDER BY created_at`)
}

func (s *postgresClientStore) ListAll(ctx context.Context) ([]Client, error) {
	return s.list(ctx, `ORDER BY created_at DESC`)
}

func (s *postgresClientStore) list(ctx context.Context, whereOrderBy string) ([]Client, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+clientColumns+` FROM oauth2_clients `+whereOrderBy)
	if err != nil {
		return nil, fmt.Errorf("list: %w", err)
	}
	defer rows.Close()

	var result []Client
	for rows.Next() {
		c, err := scanClient(rows)
		if err != nil {
			return nil, fmt.Errorf("list scan: %w", err)
		}
		result = append(result, *c)
	}
	return result, nil
}

// randomHex genera un token esadecimale casuale di n byte, con un prefisso
// opzionale (es. "cli_" per gli id client, leggibile a colpo d'occhio).
func randomHex(prefix string, n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return prefix + hex.EncodeToString(b), nil
}

// pqStringArray è un helper per leggere TEXT[] da PostgreSQL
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

	// Formato PostgreSQL: {val1,val2,val3}
	str = strings.TrimPrefix(str, "{")
	str = strings.TrimSuffix(str, "}")
	if str == "" {
		*a = []string{}
		return nil
	}

	*a = strings.Split(str, ",")
	return nil
}
