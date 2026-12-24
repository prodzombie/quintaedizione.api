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
			return &monsters.Monster{Speed: monsters.Speed{Swim: "40 ft."}}, nil
		}), nil)
		response, err := h.GetMonster(t.Context(), &pb.GetMonsterRequest{Slug: "aboleth"})
		if err != nil || response.GetMonster().GetSpeed().GetSwim() != "40 ft." {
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
		return &monsters.Monster{Slug: "aboleth", Name: "Aboleth", Size: "Large"}, nil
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
		return &monsters.Monster{Slug: "owlbear", Name: "Owlbear", Type: "monstrosity", ChallengeRating: 3, XP: 700}, nil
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
			ArmorClass: []monsters.ArmorClass{
				{Type: "natural", Value: 17},
				{Value: 18, Armor: []monsters.Reference{{Slug: "plate", Name: "Plate"}}},
			},
			DamageResistances:   []string{"fire", "cold"},
			DamageImmunities:    []string{},
			ConditionImmunities: []monsters.Reference{{Slug: "frightened", Name: "Frightened", Note: "while raging"}},
		}, nil
	}), nil)
	response, err := handler.GetMonster(t.Context(), &pb.GetMonsterRequest{Slug: "owlbear"})
	if err != nil {
		t.Fatal(err)
	}
	got := response.GetMonster()
	if len(got.GetArmorClass()) != 2 || got.GetArmorClass()[0].GetType() != "natural" || got.GetArmorClass()[1].GetArmor()[0].GetSlug() != "plate" {
		t.Fatalf("armor class = %v, want both edition shapes", got.GetArmorClass())
	}
	if len(got.GetDamageResistances()) != 2 || got.GetDamageResistances()[0] != "fire" || len(got.GetDamageImmunities()) != 0 || len(got.GetConditionImmunities()) != 1 || got.GetConditionImmunities()[0].GetNote() != "while raging" {
		t.Fatalf("defenses = %v / %v / %v, want resistance values, empty immunity list and condition note", got.GetDamageResistances(), got.GetDamageImmunities(), got.GetConditionImmunities())
	}
}

func TestGetMonsterTypedStatBlock(t *testing.T) {
	attackBonus := int32(9)
	zeroModifier := int32(0)
	dcValue := int32(14)
	emptyComponents := []string{}
	xpInLair := int64(1000)
	actions := []monsters.Action{{
		ID: "actions-1", Name: "Multiattack", Description: monsters.Paragraphs{"The monster attacks."},
		Actions: []monsters.ActionCount{{ActionID: "actions-2", ActionName: "Tentacle", Count: "2", Type: "melee"}},
		ActionOptions: &monsters.ActionOptions{Choose: 1, Type: "action", From: &monsters.OptionSet{
			OptionSetType: "options_array",
			Options: []monsters.ActionOption{
				{OptionType: "action", ActionID: "actions-3", ActionName: "Bite", Count: "1", Type: "melee"},
				{OptionType: "action", ActionName: "Fear", SpellSlug: "fear", Count: "1", Type: "special"},
			},
		}},
		AttackBonus:  &attackBonus,
		Damage:       []monsters.Damage{{DamageDice: "2d6+5", DamageType: &monsters.Reference{Slug: "bludgeoning", Name: "Bludgeoning"}}},
		DC:           &monsters.DifficultyClass{DCType: &monsters.Reference{Slug: "str", Name: "STR"}, DCValue: &dcValue, SuccessType: "none"},
		Spellcasting: &monsters.Spellcasting{Modifier: &zeroModifier, ComponentsRequired: &emptyComponents},
	}}
	handler := NewGRPCHandler(detailFunc(func(context.Context, string) (*monsters.Monster, error) {
		return &monsters.Monster{
			Slug: "aboleth", Name: "Aboleth", Size: "Large", Type: "aberration", ChallengeRating: 10, XP: 5900,
			Speed:   monsters.Speed{Walk: "10 ft.", Swim: "40 ft."},
			Actions: &actions, XPInLair: &xpInLair,
		}, nil
	}), nil)
	response, err := handler.GetMonster(t.Context(), &pb.GetMonsterRequest{Slug: "aboleth"})
	if err != nil {
		t.Fatal(err)
	}
	got := response.GetMonster()
	if got.GetSpeed().GetWalk() != "10 ft." || got.GetSpeed().GetSwim() != "40 ft." || got.GetXpInLair() != 1000 {
		t.Fatalf("movement/reward = %v, want walk/swim speeds and lair XP", got)
	}
	if len(got.GetActions()) != 1 {
		t.Fatalf("expected one multiattack, got %v", got.GetActions())
	}
	multi := got.Actions[0]
	options := multi.GetActionOptions().GetFrom().GetOptions()
	if multi.Id != "actions-1" || len(multi.Actions) != 1 || multi.Actions[0].ActionId != "actions-2" ||
		len(options) != 2 || options[0].GetActionName() != "Bite" || options[0].ActionId != "actions-3" || options[1].SpellSlug != "fear" {
		t.Fatalf("multiattack references lost: %v", multi)
	}
	if len(multi.Damage) != 1 || multi.Damage[0].GetDamageType().GetSlug() != "bludgeoning" || multi.GetDc().GetDcValue() != 14 {
		t.Fatalf("typed damage and DC lost: %v", multi)
	}
	if got.GetActions()[0].GetSpellcasting().Modifier == nil || got.GetActions()[0].GetSpellcasting().GetModifier() != 0 {
		t.Fatalf("spellcasting modifier = %v, want present zero", got.GetActions()[0].GetSpellcasting())
	}
}
