package search

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/prodzombie/quintaedizione.api/internal/cataloglanguage"
)

type loaderFunc func(context.Context, string, string) ([]Entry, error)

func (f loaderFunc) Load(ctx context.Context, edition, language string) ([]Entry, error) {
	return f(ctx, edition, language)
}

func TestServiceRetriesFailedProjectionLoad(t *testing.T) {
	loads := 0
	service := NewService("5.5e", loaderFunc(func(context.Context, string, string) ([]Entry, error) {
		loads++
		if loads == 1 {
			return nil, errors.New("temporary read failure")
		}
		return []Entry{{Type: "spells", ID: "palla-di-fuoco", Name: "Palla di fuoco", Language: "en", Edition: "5.5e"}}, nil
	}))
	ctx := cataloglanguage.WithLanguage(context.Background(), "en")

	if _, err := service.Find(ctx, "uoc"); err == nil {
		t.Fatal("first Find succeeded, want the load error")
	}
	if results, err := service.Find(ctx, "uoc"); err != nil || len(results) != 1 {
		t.Fatalf("retry Find(uoc) = %#v, %v; want one result", results, err)
	}
	if loads != 2 {
		t.Fatalf("projection loaded %d times, want a retry", loads)
	}
}

func TestServiceSkipsLoadingForShortFragment(t *testing.T) {
	loads := 0
	service := NewService("5.5e", loaderFunc(func(context.Context, string, string) ([]Entry, error) {
		loads++
		return nil, nil
	}))
	ctx := cataloglanguage.WithLanguage(context.Background(), "it")

	results, err := service.Find(ctx, "iè")
	if err != nil || len(results) != 0 {
		t.Fatalf("Find(iè) = %#v, %v; want an empty result", results, err)
	}
	if loads != 0 {
		t.Fatalf("short fragment loaded the projection %d times, want no load", loads)
	}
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

func TestD02ContinuesAfterFullSearchDocumentPage(t *testing.T) {
	entries := make([]Entry, 21)
	for i := range entries {
		entries[i] = Entry{Type: "spells", ID: fmt.Sprintf("spell-%02d", i), Name: fmt.Sprintf("Spell %02d", i), Language: "it", Edition: "5.5e"}
	}
	service := NewService("5.5e", loaderFunc(func(context.Context, string, string) ([]Entry, error) { return entries, nil }))
	ctx := cataloglanguage.WithLanguage(context.Background(), "it")
	first, revision, token, err := service.ListSearchDocuments(ctx, "", 20)
	if err != nil || len(first) != 20 || token == "" {
		t.Fatalf("first page len/token/error = %d/%q/%v", len(first), token, err)
	}
	second, nextRevision, next, err := service.ListSearchDocuments(ctx, token, 20)
	if err != nil || len(second) != 1 || next != "" || nextRevision != revision {
		t.Fatalf("second page = %d/%q/%q/%v", len(second), next, nextRevision, err)
	}
	got := append(first, second...)
	if len(got) != 21 {
		t.Fatalf("walked %d entries, want 21", len(got))
	}
	for i, entry := range got {
		if want := fmt.Sprintf("spell-%02d", i); entry.ID != want {
			t.Fatalf("entry %d = %q, want %q", i, entry.ID, want)
		}
	}
	if _, _, _, err := service.ListSearchDocuments(ctx, "", 20); err != nil {
		t.Fatalf("repeated first page = %v", err)
	}
	if got := append(got[:20:20], second...); len(got) != 21 || got[20].ID != "spell-20" {
		t.Fatalf("append to a page affected later data: %v", got)
	}
	third, _, _, err := service.ListSearchDocuments(ctx, token, 20)
	if err != nil || len(third) != 1 || third[0].ID != "spell-20" {
		t.Fatalf("repeated continuation = %#v, %v", third, err)
	}
}

func TestD03RejectsContinuationFromDifferentCatalogRevision(t *testing.T) {
	entries := make([]Entry, 21)
	for i := range entries {
		entries[i] = Entry{Type: "spells", ID: fmt.Sprintf("spell-%02d", i), Name: fmt.Sprintf("Spell %02d", i), Language: "it", Edition: "5.5e"}
	}
	loader := loaderFunc(func(context.Context, string, string) ([]Entry, error) { return entries, nil })
	service := NewService("5.5e", loader)
	ctx := cataloglanguage.WithLanguage(context.Background(), "it")
	_, _, token, err := service.ListSearchDocuments(ctx, "", 20)
	if err != nil {
		t.Fatal(err)
	}
	entries[0].Name = "Changed"
	refreshedService := NewService("5.5e", loader)
	if _, _, _, err := refreshedService.ListSearchDocuments(ctx, token, 20); !errors.Is(err, ErrInvalidPageToken) {
		t.Fatalf("stale continuation error = %v, want invalid page token", err)
	}
}

func TestD06AttachesEnglishNameByFullIdentity(t *testing.T) {
	rows := []Entry{
		{Type: "subclasses", ID: "shared", ClassSlug: "barbarian", Name: "Via A", Language: "it", Edition: "5.5e"},
		{Type: "subclasses", ID: "shared", ClassSlug: "fighter", Name: "Via B", Language: "it", Edition: "5.5e"},
		{Type: "subclasses", ID: "shared", ClassSlug: "barbarian", Name: "Way A", Language: "en", Edition: "5.5e"},
		{Type: "subclasses", ID: "shared", ClassSlug: "barbarian", Name: "Way old", Language: "en", Edition: "5e"},
	}
	s := NewService("5.5e", loaderFunc(func(context.Context, string, string) ([]Entry, error) { return rows, nil }))
	ctx := cataloglanguage.WithLanguage(context.Background(), "it")
	items, _, _, err := s.ListSearchDocuments(ctx, "", 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 || items[0].EnglishName != "Way A" || items[1].EnglishName != "" {
		t.Fatalf("items = %#v", items)
	}
}

func TestD14CatalogOrderIsStableForScopedIdentityCollisions(t *testing.T) {
	rows := []Entry{{Type: "subclasses", ID: "same", ClassSlug: "z-class", Name: "Via", Language: "it", Edition: "5.5e"}, {Type: "subclasses", ID: "same", ClassSlug: "a-class", Name: "Via", Language: "it", Edition: "5.5e"}}
	load := func(values []Entry) *Service {
		return NewService("5.5e", loaderFunc(func(context.Context, string, string) ([]Entry, error) { return values, nil }))
	}
	ctx := cataloglanguage.WithLanguage(context.Background(), "it")
	first, revision, _, err := load(rows).ListSearchDocuments(ctx, "", 20)
	if err != nil {
		t.Fatal(err)
	}
	second, otherRevision, _, err := load([]Entry{rows[1], rows[0]}).ListSearchDocuments(ctx, "", 20)
	if err != nil {
		t.Fatal(err)
	}
	if revision != otherRevision || len(first) != 2 || first[0].ClassSlug != "a-class" || second[0].ClassSlug != "a-class" {
		t.Fatalf("orders/revisions = %#v/%q and %#v/%q", first, revision, second, otherRevision)
	}
}
