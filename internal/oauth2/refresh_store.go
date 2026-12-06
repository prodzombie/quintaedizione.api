package oauth2

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"time"
)

// RefreshTokenStore gestisce l'emissione, la rotazione e la revoca dei
// refresh token. Il valore del token è casuale ad alta entropia; solo il
// suo hash sha256 viene persistito (i refresh token non sono password a
// bassa entropia: sha256 basta ed è più veloce di bcrypt).
type RefreshTokenStore interface {
	// Issue genera un nuovo refresh token per il consumer (client M2M o
	// utente fisico) e lo salva (hash). Restituisce il valore in chiaro:
	// non è più recuperabile dopo questa chiamata.
	Issue(ctx context.Context, ownerType, ownerID string, ttl time.Duration) (token string, err error)
	// Rotate valida il token presentato (hash, scadenza, non revocato), lo
	// marca revocato e ne emette uno nuovo per lo stesso owner.
	Rotate(ctx context.Context, presentedToken string, ttl time.Duration) (newToken, ownerType, ownerID string, err error)
	// Revoke invalida un refresh token (es. su logout).
	Revoke(ctx context.Context, presentedToken string) error
}

type postgresRefreshTokenStore struct {
	db *sql.DB
}

func NewPostgresRefreshTokenStore(db *sql.DB) RefreshTokenStore {
	return &postgresRefreshTokenStore{db: db}
}

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func (s *postgresRefreshTokenStore) Issue(ctx context.Context, ownerType, ownerID string, ttl time.Duration) (string, error) {
	token, err := randomHex("", 32)
	if err != nil {
		return "", fmt.Errorf("Issue: %w", err)
	}
	// .UTC(): colonna "timestamp without time zone" con sessione DB in GMT —
	// vedi lo stesso fix in internal/utenti (password_scade_il).
	_, err = s.db.ExecContext(ctx, `
		INSERT INTO oauth2_refresh_tokens (token_hash, owner_type, owner_id, scadenza)
		VALUES ($1, $2, $3, $4)
	`, hashToken(token), ownerType, ownerID, time.Now().UTC().Add(ttl))
	if err != nil {
		return "", fmt.Errorf("Issue insert: %w", err)
	}
	return token, nil
}

func (s *postgresRefreshTokenStore) Rotate(ctx context.Context, presentedToken string, ttl time.Duration) (string, string, string, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", "", "", fmt.Errorf("Rotate begin: %w", err)
	}
	defer tx.Rollback()

	var ownerType, ownerID string
	var scadenza time.Time
	var revocatoIl sql.NullTime
	hash := hashToken(presentedToken)
	err = tx.QueryRowContext(ctx, `
		SELECT owner_type, owner_id, scadenza, revocato_il
		FROM oauth2_refresh_tokens
		WHERE token_hash = $1
		FOR UPDATE
	`, hash).Scan(&ownerType, &ownerID, &scadenza, &revocatoIl)
	if err == sql.ErrNoRows {
		return "", "", "", fmt.Errorf("Rotate: refresh token non valido")
	}
	if err != nil {
		return "", "", "", fmt.Errorf("Rotate select: %w", err)
	}
	if revocatoIl.Valid {
		return "", "", "", fmt.Errorf("Rotate: refresh token revocato")
	}
	if time.Now().After(scadenza) {
		return "", "", "", fmt.Errorf("Rotate: refresh token scaduto")
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE oauth2_refresh_tokens SET revocato_il = CURRENT_TIMESTAMP WHERE token_hash = $1
	`, hash); err != nil {
		return "", "", "", fmt.Errorf("Rotate revoke: %w", err)
	}

	newToken, err := randomHex("", 32)
	if err != nil {
		return "", "", "", fmt.Errorf("Rotate new token: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO oauth2_refresh_tokens (token_hash, owner_type, owner_id, scadenza)
		VALUES ($1, $2, $3, $4)
	`, hashToken(newToken), ownerType, ownerID, time.Now().UTC().Add(ttl)); err != nil {
		return "", "", "", fmt.Errorf("Rotate insert: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return "", "", "", fmt.Errorf("Rotate commit: %w", err)
	}

	return newToken, ownerType, ownerID, nil
}

func (s *postgresRefreshTokenStore) Revoke(ctx context.Context, presentedToken string) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE oauth2_refresh_tokens SET revocato_il = CURRENT_TIMESTAMP
		WHERE token_hash = $1 AND revocato_il IS NULL
	`, hashToken(presentedToken))
	if err != nil {
		return fmt.Errorf("Revoke: %w", err)
	}
	return nil
}
