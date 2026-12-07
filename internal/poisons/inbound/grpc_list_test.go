package inbound

import (
	"context"
	"testing"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/poisons/v1"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
)

func TestListPoisons(t *testing.T) {
	ctx := t.Context()
	handler := NewGRPCHandler(nil, func(got context.Context) ([]platformmongo.Summary, error) {
		if got != ctx {
			t.Fatal("list reader received a different context")
		}
		return []platformmongo.Summary{{Slug: "assassins-blood", Name: "Assassin's Blood"}}, nil
	})
	resp, err := handler.ListPoisons(ctx, &pb.ListPoisonsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	items := resp.GetItems()
	if len(items) != 1 || items[0].GetSlug() != "assassins-blood" || items[0].GetName() != "Assassin's Blood" {
		t.Fatalf("ListPoisons = %v, want Assassin's Blood", items)
	}
}
