package inbound

import (
	"context"
	"testing"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/magicitems/v1"
	"github.com/prodzombie/quintaedizione.api/internal/magicitems"
)

type detailFunc func(context.Context, string) (*magicitems.MagicItem, error)

func (f detailFunc) GetDetail(ctx context.Context, slug string) (*magicitems.MagicItem, error) {
	return f(ctx, slug)
}

func TestGetMagicItem(t *testing.T) {
	ctx := t.Context()
	handler := &GRPCHandler{service: detailFunc(func(got context.Context, slug string) (*magicitems.MagicItem, error) {
		if got != ctx || slug != "adamantine-armor" {
			t.Fatalf("unexpected lookup context or slug %q", slug)
		}
		return &magicitems.MagicItem{Slug: "adamantine-armor", Name: "Adamantine Armor", Rarity: magicitems.Rarity{Name: "Uncommon"}}, nil
	})}
	resp, err := handler.GetMagicItem(ctx, &pb.GetMagicItemRequest{Slug: "adamantine-armor"})
	if err != nil {
		t.Fatal(err)
	}
	detail := resp.GetMagicItem()
	if detail.GetSlug() != "adamantine-armor" || detail.GetName() != "Adamantine Armor" || detail.GetRarity().GetName() != "Uncommon" {
		t.Fatalf("GetMagicItem = %v, want Adamantine Armor with rarity_name %q", detail, "Uncommon")
	}
}
