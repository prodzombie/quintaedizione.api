package inbound

import (
	"context"
	"testing"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/monsters/v1"
	"github.com/prodzombie/quintaedizione.api/internal/monsters"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type detailFunc func(context.Context, string) (*monsters.Monster, error)

func (f detailFunc) GetDetail(ctx context.Context, slug string) (*monsters.Monster, error) {
	return f(ctx, slug)
}

func TestMonsterSwimSpeed(t *testing.T) {
	for _, nested := range []any{bson.D{{Key: "swim", Value: "40 ft."}}, bson.M{"swim": "40 ft."}, map[string]any{"swim": "40 ft."}} {
		h := NewGRPCHandler(detailFunc(func(context.Context, string) (*monsters.Monster, error) {
			return &monsters.Monster{"speed": nested}, nil
		}), nil)
		response, err := h.GetMonster(t.Context(), &pb.GetMonsterRequest{Slug: "aboleth"})
		if err != nil || response.GetMonster().GetSwimSpeed() != "40 ft." {
			t.Fatalf("GetMonster(%T) = %v, %v; want swim_speed %q", nested, response, err, "40 ft.")
		}
	}
}

func TestGetMonster(t *testing.T) {
	ctx := t.Context()
	handler := &GRPCHandler{service: detailFunc(func(got context.Context, slug string) (*monsters.Monster, error) {
		if got != ctx || slug != "aboleth" {
			t.Fatalf("unexpected lookup context or slug %q", slug)
		}
		return &monsters.Monster{"slug": "aboleth", "name": "Aboleth", "size": "Large"}, nil
	})}
	resp, err := handler.GetMonster(ctx, &pb.GetMonsterRequest{Slug: "aboleth"})
	if err != nil {
		t.Fatal(err)
	}
	detail := resp.GetMonster()
	if detail.GetSlug() != "aboleth" || detail.GetName() != "Aboleth" || detail.GetSize() != "Large" {
		t.Fatalf("GetMonster = %v, want Aboleth with size %q", detail, "Large")
	}
}

func TestGetMonsterClassificationAndXP(t *testing.T) {
	handler := NewGRPCHandler(detailFunc(func(context.Context, string) (*monsters.Monster, error) {
		return &monsters.Monster{"slug": "owlbear", "name": "Owlbear", "type": "monstrosity", "challenge_rating": 3.0, "xp": int32(700)}, nil
	}), nil)
	response, err := handler.GetMonster(t.Context(), &pb.GetMonsterRequest{Slug: "owlbear"})
	if err != nil {
		t.Fatal(err)
	}
	got := response.GetMonster()
	if got.GetType() != "monstrosity" || got.GetChallengeRating() != 3 || got.GetXp() != 700 {
		t.Fatalf("monster classification/reward = %v, want monstrosity CR 3 XP 700", got)
	}
}

func TestGetMonsterDefenses(t *testing.T) {
	handler := NewGRPCHandler(detailFunc(func(context.Context, string) (*monsters.Monster, error) {
		return &monsters.Monster{
			"armor_class": []any{
				map[string]any{"type": "natural", "value": int32(17)},
				map[string]any{"value": int32(18), "armor": map[string]any{"index": "plate", "name": "Plate", "url": "/api/2014/equipment/plate"}},
			},
			"damage_resistances": []any{"fire", "cold"},
			"damage_immunities":  []any{},
		}, nil
	}), nil)
	response, err := handler.GetMonster(t.Context(), &pb.GetMonsterRequest{Slug: "owlbear"})
	if err != nil {
		t.Fatal(err)
	}
	got := response.GetMonster()
	if len(got.GetArmorClass()) != 2 || got.GetArmorClass()[0].GetType() != "natural" || got.GetArmorClass()[1].GetArmor().GetIndex() != "plate" {
		t.Fatalf("armor class = %v, want both edition shapes", got.GetArmorClass())
	}
	if len(got.GetDamageResistances()) != 2 || got.GetDamageResistances()[0] != "fire" || got.DamageImmunities == nil || len(got.GetDamageImmunities()) != 0 {
		t.Fatalf("defenses = %v / %v, want values and present empty list", got.GetDamageResistances(), got.DamageImmunities)
	}
}
