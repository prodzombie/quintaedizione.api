package oauth2

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"
)

// RateLimitMiddleware applica il tetto giornaliero di chiamate per client,
// in base al tier. Va sempre applicato DOPO Authenticate (legge i claims
// JWT dal context tramite GetClaims).
type RateLimitMiddleware struct {
	quota *QuotaChecker
}

func NewRateLimitMiddleware(quota *QuotaChecker) *RateLimitMiddleware {
	return &RateLimitMiddleware{quota: quota}
}

// Limit incrementa/verifica la quota giornaliera del client autenticato.
func (m *RateLimitMiddleware) Limit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims := GetClaims(r)
		if claims == nil {
			// Nessun claim in context: Authenticate non è stato eseguito
			// prima di questo middleware (errore di wiring, non di
			// richiesta) — non è compito di RateLimit gestire
			// l'autenticazione, si lascia proseguire.
			next.ServeHTTP(w, r)
			return
		}

		allowed, limite, conteggio, err := m.quota.CheckAndIncrement(r.Context(), claims.OwnerType, claims.OwnerID, claims.Tier)
		if err != nil {
			writeAuthError(w, http.StatusInternalServerError, "Errore controllo quota")
			return
		}

		if limite != nil {
			w.Header().Set("X-RateLimit-Limit", strconv.Itoa(*limite))
			remaining := *limite - conteggio
			if remaining < 0 {
				remaining = 0
			}
			w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(remaining))
		}

		if !allowed {
			w.Header().Set("Retry-After", strconv.Itoa(secondsUntilMidnight()))
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusTooManyRequests)
			json.NewEncoder(w).Encode(map[string]string{
				"errore": "Limite giornaliero di chiamate superato",
			})
			return
		}

		next.ServeHTTP(w, r)
	})
}

func secondsUntilMidnight() int {
	now := time.Now()
	midnight := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, now.Location())
	return int(time.Until(midnight).Seconds())
}
