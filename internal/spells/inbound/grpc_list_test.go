package inbound

import (
	"context"
	"testing"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/spells/v1"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
)

func TestListSpells(t *testing.T) {
	ctx := t.Context()
	handler := NewGRPCHandler(nil, func(got context.Context) ([]platformmongo.Summary, error) {
		if got != ctx {
			t.Fatal("list reader received a different context")
		}
		return []platformmongo.Summary{{Slug: "acid-arrow", Name: "Acid Arrow"}}, nil
	})
	resp, err := handler.ListSpells(ctx, &pb.ListSpellsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	items := resp.GetItems()
	if len(items) != 1 || items[0].GetSlug() != "acid-arrow" || items[0].GetName() != "Acid Arrow" {
		t.Fatalf("ListSpells = %v, want Acid Arrow", items)
	}
}
