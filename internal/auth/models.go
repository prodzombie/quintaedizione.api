// internal/auth/models.go
package auth

import "time"

type APIKey struct {
    ID          string     `db:"id"`
    Key         string     `db:"key"`
    Descrizione string     `db:"descrizione"`
    Attiva      bool       `db:"attiva"`
    CreatedAt   time.Time  `db:"created_at"`
    LastUsedAt  *time.Time `db:"last_used_at"`
}