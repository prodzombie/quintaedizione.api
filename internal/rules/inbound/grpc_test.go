package inbound

import (
	"context"
	"testing"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/rules/v1"
	"github.com/prodzombie/quintaedizione.api/internal/rules"
)

type detailFunc func(context.Context, string) (*rules.Rule, error)

func (f detailFunc) GetRule(ctx context.Context, slug string) (*rules.Rule, error) {
	return f(ctx, slug)
}

func TestGetRule(t *testing.T) {
	ctx := t.Context()
	handler := &GRPCHandler{service: detailFunc(func(got context.Context, slug string) (*rules.Rule, error) {
		if got != ctx || slug != "the-order-of-combat" {
			t.Fatalf("unexpected lookup context or slug %q", slug)
		}
		return &rules.Rule{Slug: "the-order-of-combat", Name: "The Order of Combat", Navigation: &rules.Navigation{Parent: &rules.Reference{Slug: "combat"}}}, nil
	})}
	resp, err := handler.GetRule(ctx, &pb.GetRuleRequest{Slug: "the-order-of-combat"})
	if err != nil {
		t.Fatal(err)
	}
	detail := resp.GetRule()
	if detail.GetSlug() != "the-order-of-combat" || detail.GetName() != "The Order of Combat" || detail.GetNavigation().GetParent().GetSlug() != "combat" {
		t.Fatalf("GetRule = %v, want The Order of Combat with parent_slug %q", detail, "combat")
	}
}
