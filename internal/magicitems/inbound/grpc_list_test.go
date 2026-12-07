package inbound

import (
	"context"
	"testing"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/magicitems/v1"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
)

func TestListMagicItems(t *testing.T) {
	ctx := t.Context()
	handler := NewGRPCHandler(nil, func(got context.Context) ([]platformmongo.Summary, error) {
		if got != ctx {
			t.Fatal("list reader received a different context")
		}
		return []platformmongo.Summary{{Slug: "adamantine-armor", Name: "Adamantine Armor"}}, nil
	})
	resp, err := handler.ListMagicItems(ctx, &pb.ListMagicItemsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	items := resp.GetItems()
	if len(items) != 1 || items[0].GetSlug() != "adamantine-armor" || items[0].GetName() != "Adamantine Armor" {
		t.Fatalf("ListMagicItems = %v, want Adamantine Armor", items)
	}
}
