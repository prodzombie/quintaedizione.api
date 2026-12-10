package http

import (
	"github.com/prodzombie/quintaedizione.api/internal/cataloglanguage"
	"net/http"
)

// PreferredLanguage selects a supported catalog language and marks the response
// as varying by Accept-Language. English is the default.
func PreferredLanguage(w http.ResponseWriter, r *http.Request) string {
	w.Header().Add("Vary", "Accept-Language")
	return cataloglanguage.Match(r.Header.Values("Accept-Language"))
}

// CatalogLanguage negotiates the language once for all reads in the request.
func CatalogLanguage(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := cataloglanguage.WithLanguage(r.Context(), PreferredLanguage(w, r))
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
