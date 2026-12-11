package search

import (
	"context"
	"testing"

	"github.com/prodzombie/quintaedizione.api/internal/cataloglanguage"
)

type loaderFunc func(context.Context, string, string) ([]Entry, error)

func (f loaderFunc) Load(ctx context.Context, edition, language string) ([]Entry, error) {
	return f(ctx, edition, language)
}

func TestServiceLoadsLocalizedProjectionOnce(t *testing.T) {
	loads := 0
	service := NewService("5.5e", loaderFunc(func(_ context.Context, edition, language string) ([]Entry, error) {
		loads++
		if edition != "5.5e" || language != "it" {
			t.Fatalf("Load(%q, %q), want 5.5e and it", edition, language)
		}
		return []Entry{{Type: "spells", ID: "palla-di-fuoco", Name: "Palla di fuoco", Language: "it", Edition: "5.5e"}}, nil
	}))
	ctx := cataloglanguage.WithLanguage(context.Background(), "it")

	for i := 0; i < 2; i++ {
		results, err := service.Find(ctx, "uoc")
		if err != nil || len(results) != 1 || results[0].ID != "palla-di-fuoco" {
			t.Fatalf("Find(uoc) = %#v, %v; want the spell", results, err)
		}
	}
	if loads != 1 {
		t.Fatalf("projection loaded %d times, want once", loads)
	}
}
