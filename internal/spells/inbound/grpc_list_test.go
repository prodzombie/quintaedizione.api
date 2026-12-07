package inbound

import (
	"context"
	"net/url"
	"testing"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/spells/v1"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
)

func TestListSpellsLevel(t *testing.T) {
	for _, tc := range []struct {
		level int32
		query string
	}{{0, "0"}, {3, "3"}} {
		h := NewGRPCHandler(nil, func(_ context.Context, _ int32, _ string, filters url.Values) ([]platformmongo.Summary, string, error) {
			if len(filters) != 1 || len(filters["level"]) != 1 || filters.Get("level") != tc.query {
				t.Fatalf("level %d forwarded filters %v, want level=%s", tc.level, filters, tc.query)
			}
			return nil, "", nil
		})
		_, err := h.ListSpells(t.Context(), &pb.ListSpellsRequest{Level: &tc.level})
		if err != nil {
			t.Fatal(err)
		}
	}
}

func TestListSpells(t *testing.T) {
	ctx := t.Context()
	handler := NewGRPCHandler(nil, func(got context.Context, size int32, token string, filters url.Values) ([]platformmongo.Summary, string, error) {
		if size != 2 || token != "first-token" || filters != nil {
			t.Fatalf("page reader received size %d, token %q, filters %v", size, token, filters)
		}
		if got != ctx {
			t.Fatal("list reader received a different context")
		}
		return []platformmongo.Summary{{Slug: "acid-arrow", Name: "Acid Arrow"}}, "next-token", nil
	})
	resp, err := handler.ListSpells(ctx, &pb.ListSpellsRequest{PageSize: 2, PageToken: "first-token"})
	if err != nil {
		t.Fatal(err)
	}
	if resp.GetNextPageToken() != "next-token" {
		t.Fatalf("next page token = %q", resp.GetNextPageToken())
	}
	items := resp.GetItems()
	if len(items) != 1 || items[0].GetSlug() != "acid-arrow" || items[0].GetName() != "Acid Arrow" {
		t.Fatalf("ListSpells = %v, want Acid Arrow", items)
	}
}
