package monsters

import (
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestDecodeTypedIdentityAndClassification(t *testing.T) {
	data, err := bson.Marshal(bson.M{
		"slug": "fire-elemental", "name": "Fire Elemental", "size": "Large",
		"type": "elemental", "subtype": "fire", "challenge_rating": 5,
	})
	if err != nil {
		t.Fatal(err)
	}
	var got MonsterDetail
	if err := bson.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if got.Slug != "fire-elemental" || got.Name != "Fire Elemental" || got.Size != "Large" || got.Type != "elemental" || got.Subtype == nil || *got.Subtype != "fire" || got.ChallengeRating != 5 {
		t.Fatalf("decoded monster = %+v, want typed identity and classification", got)
	}

	data, err = bson.Marshal(bson.M{"type": "beast", "challenge_rating": 0})
	if err != nil {
		t.Fatal(err)
	}
	var withoutSubtype MonsterDetail
	if err := bson.Unmarshal(data, &withoutSubtype); err != nil {
		t.Fatal(err)
	}
	if withoutSubtype.Subtype != nil || withoutSubtype.ChallengeRating != 0 {
		t.Fatalf("omitted subtype and zero CR = %+v, want absent subtype and zero CR", withoutSubtype)
	}
}

func TestDecodeTypedDefensesAndActionOptions(t *testing.T) {
	data, err := bson.Marshal(bson.M{
		"armor_class": bson.A{
			bson.M{"type": "natural", "value": 17},
			bson.M{"value": 18, "armor": bson.M{"index": "plate", "name": "Plate", "url": "/api/2014/equipment/plate"}},
		},
		"damage_resistances": bson.A{"fire", "cold"},
		"damage_immunities":  bson.A{},
		"actions": bson.A{bson.M{
			"name": "Multiattack", "description": "The monster attacks.",
			"actions":        bson.A{bson.M{"action_name": "Claw", "count": "2", "type": "melee"}},
			"action_options": bson.M{"choose": 1, "type": "actions", "from": bson.A{bson.M{"action_name": "Bite", "count": "1", "type": "melee"}}},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var got MonsterDetail
	if err := bson.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if len(got.ArmorClass) != 2 || got.ArmorClass[0].Type != "natural" || got.ArmorClass[1].Armor == nil || got.ArmorClass[1].Armor.Index != "plate" {
		t.Fatalf("armor class = %+v, want both edition shapes", got.ArmorClass)
	}
	if got.DamageResistances == nil || len(got.DamageResistances) != 2 || got.DamageImmunities == nil || len(got.DamageImmunities) != 0 {
		t.Fatalf("defense lists = %+v / %+v, want values and present empty list", got.DamageResistances, got.DamageImmunities)
	}
	if len(got.Actions) != 1 || got.Actions[0].Actions[0].ActionName != "Claw" || got.Actions[0].ActionOptions == nil || got.Actions[0].ActionOptions.From[0].ActionName != "Bite" {
		t.Fatalf("actions = %+v, want typed actions and options", got.Actions)
	}
}
