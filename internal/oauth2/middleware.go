package oauth2

import (
    "context"
    "encoding/json"
    "net/http"
    "strings"
)

// contextKey per i claims nel context
type contextKey string

const ClaimsContextKey contextKey = "oauth2_claims"

// Middleware valida il JWT per ogni richiesta
type Middleware struct {
    tokenManager *TokenManager
}

func NewMiddleware(tokenManager *TokenManager) *Middleware {
    return &Middleware{tokenManager: tokenManager}
}

// Authenticate valida il Bearer token JWT
func (m *Middleware) Authenticate(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        // Estrai il Bearer token dall'header Authorization
        authHeader := r.Header.Get("Authorization")
        if authHeader == "" {
            writeAuthError(w, http.StatusUnauthorized, "Token mancante")
            return
        }

        parts := strings.SplitN(authHeader, " ", 2)
        if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
            writeAuthError(w, http.StatusUnauthorized, "Formato Authorization non valido, atteso: Bearer <token>")
            return
        }

        tokenString := parts[1]

        // Valida il JWT
        claims, err := m.tokenManager.Validate(tokenString)
        if err != nil {
            writeAuthError(w, http.StatusUnauthorized, "Token non valido o scaduto")
            return
        }

        // Inserisce i claims nel context per uso negli handler
        ctx := context.WithValue(r.Context(), ClaimsContextKey, claims)
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}

// GetClaims estrae i claims dal context
func GetClaims(r *http.Request) *Claims {
    claims, _ := r.Context().Value(ClaimsContextKey).(*Claims)
    return claims
}

// HasScope verifica se uno degli scope elencati è presente.
func HasScope(scopes []string, target string) bool {
    for _, s := range scopes {
        if s == target {
            return true
        }
    }
    return false
}

// RequireScope va applicato DOPO Authenticate: risponde 403 se il consumer
// autenticato non possiede lo scope richiesto (es. "admin").
func RequireScope(scope string) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            claims := GetClaims(r)
            if claims == nil || !HasScope(claims.Scopes, scope) {
                writeAuthError(w, http.StatusForbidden, "Richiesto lo scope \""+scope+"\"")
                return
            }
            next.ServeHTTP(w, r)
        })
    }
}

func writeAuthError(w http.ResponseWriter, status int, msg string) {
    w.Header().Set("Content-Type", "application/json")
    w.Header().Set("WWW-Authenticate", `Bearer realm="quintaedizione"`)
    w.WriteHeader(status)
    json.NewEncoder(w).Encode(map[string]string{"errore": msg})
}