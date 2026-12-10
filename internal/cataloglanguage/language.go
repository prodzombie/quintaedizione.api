// Package cataloglanguage carries the language of a catalog request.
package cataloglanguage

import (
	"context"
	"strings"

	"golang.org/x/text/language"
)

type contextKey struct{}

func WithLanguage(ctx context.Context, language string) context.Context {
	return context.WithValue(ctx, contextKey{}, language)
}

func FromContext(ctx context.Context) string {
	if language, ok := ctx.Value(contextKey{}).(string); ok {
		return language
	}
	return "en"
}

var catalogLanguages = []language.Tag{language.English, language.Italian}
var catalogLanguageMatcher = language.NewMatcher(catalogLanguages)

// Match negotiates the supported language from Accept-Language field values.
func Match(values []string) string {
	_, index := language.MatchStrings(catalogLanguageMatcher, strings.Join(values, ","))
	return catalogLanguages[index].String()
}
