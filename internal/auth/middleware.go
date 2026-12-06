// internal/auth/middleware.go
package auth

import (
    "encoding/json"
    "log"
    "net/http"
)

type Middleware struct {
    repo Repository
}

func NewMiddleware(repo Repository) *Middleware {
    return &Middleware{repo: repo}
}

func (m *Middleware) Authenticate(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // Leggi la API key dall'header
        key := r.Header.Get("X-API-Key")
        if key == "" {
            writeAuthError(w, http.StatusUnauthorized, "API key mancante")
            return
        }

        // Cerca la key nel database
        apiKey, err := m.repo.FindByKey(key)
        if err != nil {
            log.Printf("errore autenticazione: %v", err)
            writeAuthError(w, http.StatusInternalServerError, "errore interno")
            return
        }
        if apiKey == nil {
            writeAuthError(w, http.StatusUnauthorized, "API key non valida o disabilitata")
            return
        }

        // Aggiorna last_used_at in background (non blocca la richiesta)
        go func() {
            if err := m.repo.UpdateLastUsed(key); err != nil {
                log.Printf("errore aggiornamento last_used_at: %v", err)
            }
        }()

        // Passa al handler successivo
        next.ServeHTTP(w, r)
    })
}

func writeAuthError(w http.ResponseWriter, status int, message string) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    json.NewEncoder(w).Encode(map[string]string{
        "errore": message,
    })
}