package common

import (
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

var (
	reSlugApostrofi  = regexp.MustCompile(`['’‘"]`)
	reSlugNonAlfanum = regexp.MustCompile(`[^a-z0-9]+`)
)

// SlugNome è lo slug di un nome come lo calcola la pipeline (slugify in
// assets/srd/srd_to_db.py): minuscolo, senza accenti e apostrofi, il resto
// diventa un trattino.
func SlugNome(nome string) string {
	var b strings.Builder
	for _, r := range norm.NFKD.String(nome) {
		if !unicode.Is(unicode.Mn, r) {
			b.WriteRune(r)
		}
	}
	s := strings.ToLower(strings.TrimSpace(b.String()))
	s = reSlugApostrofi.ReplaceAllString(s, "")
	return strings.Trim(reSlugNonAlfanum.ReplaceAllString(s, "-"), "-")
}
