package grpc

import (
	"context"
	"net/url"
	"testing"

	"github.com/prodzombie/quintaedizione.api/internal/cataloglanguage"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
	"github.com/prodzombie/quintaedizione.api/internal/shared"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestContinuationRequiresOriginalQuery(t *testing.T) {
	first := platformmongo.Summary{Name: "Twin", Slug: "a"}
	args := url.Values{"class_slug": {"wizard"}}
	fetch := func(_ context.Context, filter shared.CursorListFilter, _ url.Values) ([]platformmongo.Summary, bool, error) {
		if filter.After == nil {
			return []platformmongo.Summary{first}, true, nil
		}
		if filter.After.Name != first.Name || filter.After.ID != first.Slug || filter.Limit != 2 {
			t.Fatalf("unexpected continuation filter: %+v", filter)
		}
		return []platformmongo.Summary{{Name: "Twin", Slug: "b"}}, false, nil
	}
	reader := NewPageReader("subclasses", "5e", fetch)
	_, token, err := reader(t.Context(), 1, "", args)
	if err != nil || token == "" {
		t.Fatalf("first page token = %q, err = %v", token, err)
	}
	items, end, err := reader(t.Context(), 2, token, args)
	if err != nil || end != "" || len(items) != 1 || items[0].Slug != "b" {
		t.Fatalf("second page = %v, %q, %v", items, end, err)
	}
	for _, invalid := range []struct {
		resource, edition, token string
		filters                  url.Values
	}{
		{"subclasses", "5e", "invalid!", args},
		{"classes", "5e", token, args},
		{"subclasses", "5.5e", token, args},
		{"subclasses", "5e", token, url.Values{"class_slug": {"fighter"}}},
		{"subclasses", "5e", token, nil},
	} {
		reject := NewPageReader(invalid.resource, invalid.edition, func(context.Context, shared.CursorListFilter, url.Values) ([]platformmongo.Summary, bool, error) {
			t.Fatal("invalid token reached the database")
			return nil, false, nil
		})
		_, _, err := reject(t.Context(), 1, invalid.token, invalid.filters)
		if err == nil || status.Code(ReadError(err, invalid.resource, "")) != codes.InvalidArgument {
			t.Errorf("unexpected error for %s/%s %v: %v", invalid.resource, invalid.edition, invalid.filters, err)
		}
	}
}

func TestCatalogPageSize(t *testing.T) {
	for _, tc := range []struct {
		size int32
		want int
	}{{0, shared.DefaultLimit}, {1, 1}, {shared.MaxLimit + 1, shared.MaxLimit}, {-1, 0}} {
		got, err := pageLimit(tc.size)
		if got != tc.want || (err != nil) != (tc.size < 0) {
			t.Errorf("pageLimit(%d) = %d, %v", tc.size, got, err)
		}
		if err != nil && status.Code(ReadError(err, "spells", "")) != codes.InvalidArgument {
			t.Errorf("pageLimit(%d) returned %v, want invalid argument", tc.size, err)
		}
	}
}

func TestContinuationRequiresOriginalLanguage(t *testing.T) {
	reader := NewPageReader("spells", "5e", func(context.Context, shared.CursorListFilter, url.Values) ([]platformmongo.Summary, bool, error) {
		return []platformmongo.Summary{{Name: "Luce", Slug: "light"}}, true, nil
	})
	italian := cataloglanguage.WithLanguage(t.Context(), "it")
	_, token, err := reader(italian, 1, "", nil)
	if err != nil || token == "" {
		t.Fatalf("first page token = %q, err = %v", token, err)
	}
	if _, _, err := reader(t.Context(), 1, token, nil); err == nil {
		t.Fatal("English request accepted an Italian continuation")
	}
}
