
package auth

import (
    "database/sql"
    "fmt"
)

type Repository interface {
    FindByKey(key string) (*APIKey, error)
    UpdateLastUsed(key string) error
}

type postgresRepository struct {
    db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
    return &postgresRepository{db: db}
}

func (r *postgresRepository) FindByKey(key string) (*APIKey, error) {
    var apiKey APIKey

    query := `
        SELECT id, key, descrizione, attiva, created_at, last_used_at
        FROM api_keys
        WHERE key = $1 AND attiva = true
    `

    err := r.db.QueryRow(query, key).Scan(
        &apiKey.ID,
        &apiKey.Key,
        &apiKey.Descrizione,
        &apiKey.Attiva,
        &apiKey.CreatedAt,
        &apiKey.LastUsedAt,
    )
    if err == sql.ErrNoRows {
        return nil, nil // key non trovata
    }
    if err != nil {
        return nil, fmt.Errorf("FindByKey: %w", err)
    }

    return &apiKey, nil
}

func (r *postgresRepository) UpdateLastUsed(key string) error {
    query := `
        UPDATE api_keys 
        SET last_used_at = CURRENT_TIMESTAMP 
        WHERE key = $1
    `
    _, err := r.db.Exec(query, key)
    if err != nil {
        return fmt.Errorf("UpdateLastUsed: %w", err)
    }
    return nil
}