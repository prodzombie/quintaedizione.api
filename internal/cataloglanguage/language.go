// Package cataloglanguage carries the language of a catalog request.
package cataloglanguage

import "context"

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
