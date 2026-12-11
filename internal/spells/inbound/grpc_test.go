package inbound

import (
	"context"
	"testing"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/spells/v1"
	"github.com/prodzombie/quintaedizione.api/internal/spells"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type detailFunc func(context.Context, string) (*spells.Spell, error)

func (f detailFunc) GetDetail(ctx context.Context, slug string) (*spells.Spell, error) {
	return f(ctx, slug)
}

func TestSpellSchoolSlug(t *testing.T) {
	for _, nested := range []any{bson.D{{Key: "slug", Value: "evocation"}}, bson.M{"slug": "evocation"}, map[string]any{"slug": "evocation"}} {
		h := NewGRPCHandler(detailFunc(func(context.Context, string) (*spells.Spell, error) { return &spells.Spell{"school": nested}, nil }), nil)
		response, err := h.GetSpell(t.Context(), &pb.GetSpellRequest{Slug: "acid-arrow"})
		if err != nil || response.GetSpell().GetSchool().GetSlug() != "evocation" {
			t.Fatalf("GetSpell(%T) = %v, %v; want school_slug %q", nested, response, err, "evocation")
		}
	}
}

func TestGetSpell(t *testing.T) {
	ctx := t.Context()
	handler := &GRPCHandler{service: detailFunc(func(got context.Context, slug string) (*spells.Spell, error) {
		if got != ctx || slug != "acid-arrow" {
			t.Fatalf("unexpected lookup context or slug %q", slug)
		}
		return &spells.Spell{"slug": "acid-arrow", "name": "Acid Arrow", "range": "90 feet"}, nil
	})}
	resp, err := handler.GetSpell(ctx, &pb.GetSpellRequest{Slug: "acid-arrow"})
	if err != nil {
		t.Fatal(err)
	}
	detail := resp.GetSpell()
	if detail.GetSlug() != "acid-arrow" || detail.GetName() != "Acid Arrow" || detail.GetTargeting().GetRange() != "90 feet" {
		t.Fatalf("GetSpell = %v, want Acid Arrow with range %q", detail, "90 feet")
	}
}
