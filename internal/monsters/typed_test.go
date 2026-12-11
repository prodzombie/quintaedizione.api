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
			bson.M{"value": 18, "armor": bson.A{bson.M{"slug": "plate", "name": "Plate"}}},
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
	if len(got.ArmorClass) != 2 || got.ArmorClass[0].Type != "natural" || len(got.ArmorClass[1].Armor) != 1 || got.ArmorClass[1].Armor[0].Slug != "plate" {
		t.Fatalf("armor class = %+v, want both edition shapes", got.ArmorClass)
	}
	if got.DamageResistances == nil || len(got.DamageResistances) != 2 || got.DamageImmunities == nil || len(got.DamageImmunities) != 0 {
		t.Fatalf("defense lists = %+v / %+v, want values and present empty list", got.DamageResistances, got.DamageImmunities)
	}
	if len(got.Actions) != 1 || got.Actions[0].Actions[0].ActionName != "Claw" || got.Actions[0].ActionOptions == nil || got.Actions[0].ActionOptions.From[0].ActionName != "Bite" {
		t.Fatalf("actions = %+v, want typed actions and options", got.Actions)
	}
}

func TestDecodeTypedMonsterStatBlockAndEditionFields(t *testing.T) {
	data, err := bson.Marshal(bson.M{
		"alignment": "neutral", "hit_points": int32(52), "hit_dice": "7d8 + 21",
		"speed":    bson.M{"walk": "30 ft.", "fly": "60 ft.", "hover": true},
		"strength": int32(16), "dexterity": int32(14), "constitution": int32(16),
		"intelligence": int32(8), "wisdom": int32(12), "charisma": int32(10),
		"senses":    bson.M{"darkvision": "60 ft.", "passive_perception": int32(13)},
		"languages": "Common", "proficiency_bonus": int32(3), "xp": int32(700),
		"xp_in_lair": int32(1000), "gear": "spear", "subtype": "shapechanger",
		"proficiencies": bson.A{}, "special_abilities": bson.A{}, "legendary_actions": bson.A{},
	})
	if err != nil {
		t.Fatal(err)
	}
	var got MonsterDetail
	if err := bson.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if got.Alignment != "neutral" || got.HitPoints != 52 || got.Speed.Walk != "30 ft." || got.Speed.Fly != "60 ft." || !got.Speed.Hover {
		t.Fatalf("combat stats = %+v, want typed HP and movement", got)
	}
	if got.Strength != 16 || got.Senses.Darkvision != "60 ft." || got.Senses.PassivePerception != 13 || got.ProficiencyBonus != 3 || got.XP != 700 {
		t.Fatalf("attributes = %+v, want typed abilities, senses, proficiency and XP", got)
	}
	if got.XPInLair == nil || *got.XPInLair != 1000 || got.Gear != "spear" || got.Subtype == nil || *got.Subtype != "shapechanger" || got.SpecialAbilities == nil || got.LegendaryActions == nil {
		t.Fatalf("edition fields = %+v, want optional edition data and present empty lists", got)
	}
}

func TestMonsterUsesTypedImportedModel(t *testing.T) {
	data, err := bson.Marshal(bson.M{
		"slug": "owlbear", "name": "Owlbear", "type": "monstrosity", "challenge_rating": 3,
		"armor_class":          bson.A{bson.M{"value": 14, "armor": bson.A{bson.M{"slug": "hide-armor", "name": "Hide Armor"}}}},
		"condition_immunities": bson.A{bson.M{"slug": "frightened", "name": "Frightened", "note": "while raging"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var got Monster
	if err := bson.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if got.Slug != "owlbear" || got.Type != "monstrosity" || got.ChallengeRating != 3 {
		t.Fatalf("monster identity = %+v, want typed classification", got)
	}
	if len(got.ArmorClass) != 1 || got.ArmorClass[0].Armor[0].Slug != "hide-armor" || len(got.ConditionImmunities) != 1 || got.ConditionImmunities[0].Note != "while raging" {
		t.Fatalf("normalized references = %+v / %+v, want typed reference arrays", got.ArmorClass, got.ConditionImmunities)
	}
}
