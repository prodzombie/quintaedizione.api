package http

import (
	"net/http"
	"strings"

	"golang.org/x/text/language"
)

var catalogLanguages = []language.Tag{language.English, language.Italian}
var catalogLanguageMatcher = language.NewMatcher(catalogLanguages)

// PreferredLanguage selects a supported catalog language and marks the response
// as varying by Accept-Language. English is the default.
func PreferredLanguage(w http.ResponseWriter, r *http.Request) string {
	w.Header().Add("Vary", "Accept-Language")
	_, index := language.MatchStrings(catalogLanguageMatcher, strings.Join(r.Header.Values("Accept-Language"), ","))
	return catalogLanguages[index].String()
}
