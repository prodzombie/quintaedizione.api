package inbound

import (
	"context"
	"testing"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/poisons/v1"
	"github.com/prodzombie/quintaedizione.api/internal/poisons"
)

type detailFunc func(context.Context, string) (*poisons.Poison, error)

func (f detailFunc) GetDetail(ctx context.Context, slug string) (*poisons.Poison, error) {
	return f(ctx, slug)
}

func TestGetPoison(t *testing.T) {
	ctx := t.Context()
	costUnit := "mo"
	handler := &GRPCHandler{service: detailFunc(func(got context.Context, slug string) (*poisons.Poison, error) {
		if got != ctx || slug != "assassins-blood" {
			t.Fatalf("unexpected lookup context or slug %q", slug)
		}
		return &poisons.Poison{Slug: "assassins-blood", Name: "Assassin's Blood", Type: "ingested", Cost: 150, CostUnit: &costUnit, Description: []string{"Poison effect."}}, nil
	})}
	resp, err := handler.GetPoison(ctx, &pb.GetPoisonRequest{Slug: "assassins-blood"})
	if err != nil {
		t.Fatal(err)
	}
	detail := resp.GetPoison()
	if detail.GetSlug() != "assassins-blood" || detail.GetName() != "Assassin's Blood" || detail.GetType() != "ingested" || detail.GetCost() != 150 || detail.GetCostUnit() != "mo" || detail.CostUnit == nil || len(detail.GetDescription()) != 1 || detail.GetDescription()[0] != "Poison effect." {
		t.Fatalf("GetPoison = %v, want Assassin's Blood with type %q", detail, "ingested")
	}
}
