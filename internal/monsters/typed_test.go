package monsters

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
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
			"action_options": bson.M{"choose": 1, "type": "action", "from": bson.M{"option_set_type": "options_array", "options": bson.A{bson.M{"option_type": "action", "action_name": "Bite", "count": "1", "type": "melee"}}}},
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
	if got.Actions == nil || len(*got.Actions) != 1 || (*got.Actions)[0].Actions[0].ActionName != "Claw" || (*got.Actions)[0].ActionOptions == nil || (*got.Actions)[0].ActionOptions.From == nil || (*got.Actions)[0].ActionOptions.From.Options[0].ActionName != "Bite" {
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
	if got.Alignment != "neutral" || got.HitPoints.Value != 52 || got.Speed.Walk != "30 ft." || got.Speed.Fly != "60 ft." || !got.Speed.Hover {
		t.Fatalf("combat stats = %+v, want typed HP and movement", got)
	}
	if got.AbilityScores.Strength != 16 || got.Senses.Darkvision != "60 ft." || got.Senses.PassivePerception != 13 || got.ProficiencyBonus != 3 || got.XP != 700 {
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

func TestDecodeTypedActionMechanicsAndOptionSets(t *testing.T) {
	data, err := bson.Marshal(bson.M{"actions": bson.A{bson.M{
		"name": "Multiattack", "description": "The monster attacks.", "multiattack_type": "actions",
		"actions": bson.A{bson.M{"action_name": "Tentacle", "count": "2", "type": "melee"}},
		"action_options": bson.M{"choose": int32(1), "type": "action", "from": bson.M{
			"option_set_type": "options_array", "options": bson.A{
				bson.M{"option_type": "action", "action_name": "Consume Memories", "count": "1", "type": "special"},
				bson.M{"option_type": "multiple", "items": bson.A{
					bson.M{"option_type": "action", "action_name": "Claws", "count": "1", "type": "melee"},
					bson.M{"option_type": "action", "action_name": "Tail", "count": "1", "type": "melee"},
				}},
			},
		}},
		"damage":       bson.A{bson.M{"damage_type": bson.M{"slug": "bludgeoning", "name": "Bludgeoning"}, "damage_dice": "2d6+5"}},
		"dc":           bson.M{"dc_type": bson.M{"slug": "str", "name": "STR"}, "dc_value": int32(14), "success_type": "none"},
		"attack_bonus": int32(9),
		"spellcasting": bson.M{"ability": bson.M{"slug": "int", "name": "INT"}, "dc": int32(14), "modifier": int32(6), "level": int32(10), "school": "wizard", "slots": bson.M{"1": int32(4)}, "components_required": bson.A{"V"}, "spells": bson.A{bson.M{"slug": "mage-hand", "name": "Mage Hand", "level": int32(0), "notes": "at will", "usage": bson.M{"type": "at will"}}}},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	var got Monster
	if err := bson.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if got.Actions == nil || len(*got.Actions) == 0 {
		t.Fatalf("actions = %+v, want one typed action", got.Actions)
	}
	action := (*got.Actions)[0]
	if action.Actions[0].ActionName != "Tentacle" || action.ActionOptions.From.OptionSetType != "options_array" || action.ActionOptions.From.Options[1].Items[0].ActionName != "Claws" {
		t.Fatalf("multiattack options = %+v, want typed option set", action)
	}
	if action.Damage[0].DamageType.Slug != "bludgeoning" || action.DC.DCType.Slug != "str" || action.DC.DCValue == nil || *action.DC.DCValue != 14 || action.AttackBonus == nil || *action.AttackBonus != 9 {
		t.Fatalf("attack mechanics = %+v, want typed damage, DC and bonus", action)
	}
	if action.Spellcasting.School != "wizard" || action.Spellcasting.Spells[0].Slug != "mage-hand" || action.Spellcasting.Spells[0].Level != 0 || action.Spellcasting.Spells[0].Usage.Type != "at will" {
		t.Fatalf("spellcasting = %+v, want typed edition-specific school and spell usage", action.Spellcasting)
	}
}

func TestMonsterJSONPreservesOptionalListShape(t *testing.T) {
	data, err := bson.Marshal(bson.M{"actions": bson.A{}, "special_abilities": bson.A{}, "reactions": bson.A{}})
	if err != nil {
		t.Fatal(err)
	}
	var present Monster
	if err := bson.Unmarshal(data, &present); err != nil {
		t.Fatal(err)
	}
	presentJSON, err := json.Marshal(present)
	if err != nil {
		t.Fatal(err)
	}
	var presentFields map[string]json.RawMessage
	if err := json.Unmarshal(presentJSON, &presentFields); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"actions", "special_abilities", "reactions"} {
		if string(presentFields[key]) != "[]" {
			t.Errorf("present empty %s = %s, want []", key, presentFields[key])
		}
	}

	var absent Monster
	absentJSON, err := json.Marshal(absent)
	if err != nil {
		t.Fatal(err)
	}
	var absentFields map[string]json.RawMessage
	if err := json.Unmarshal(absentJSON, &absentFields); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"actions", "special_abilities", "reactions"} {
		if _, ok := absentFields[key]; ok {
			t.Errorf("absent %s was serialized as %s", key, absentFields[key])
		}
	}
}

func TestDecodeNestedOptionDamageAndSpellcastingPresence(t *testing.T) {
	data, err := bson.Marshal(bson.M{"actions": bson.A{bson.M{
		"name": "Varied Strike", "description": "The monster attacks.",
		"action_options": bson.M{"choose": int32(1), "type": "action", "from": bson.M{"option_set_type": "options_array", "options": bson.A{bson.M{
			"option_type": "multiple", "description": "Choose a pair.", "items": bson.A{bson.M{"option_type": "action", "action_name": "Claw", "description": "A claw attack."}},
		}}}},
		"damage":       bson.A{bson.M{"choose": int32(1), "type": "damage", "from": bson.M{"option_set_type": "options_array", "options": bson.A{bson.M{"option_type": "damage", "damage_dice": "1d8", "damage_type": bson.M{"slug": "slashing", "name": "Slashing"}, "notes": "magical"}}}, "dc": bson.M{"dc_type": bson.M{"slug": "dex", "name": "DEX"}, "dc_value": int32(13), "success_type": "half"}}},
		"spellcasting": bson.M{"modifier": int32(0), "components_required": bson.A{}},
	}}})
	if err != nil {
		t.Fatal(err)
	}
	var got Monster
	if err := bson.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	action := (*got.Actions)[0]
	if action.ActionOptions.From.Options[0].Description[0] != "Choose a pair." || action.ActionOptions.From.Options[0].Items[0].Description[0] != "A claw attack." {
		t.Fatalf("option descriptions = %+v, want parent and child descriptions", action.ActionOptions.From.Options)
	}
	if action.Damage[0].Choose != 1 || action.Damage[0].Type != "damage" || action.Damage[0].From == nil || action.Damage[0].From.Options[0].DamageDice != "1d8" || action.Damage[0].DC.DCValue == nil || *action.Damage[0].DC.DCValue != 13 {
		t.Fatalf("damage options = %+v, want choice, typed source damage and DC", action.Damage)
	}
	if action.Spellcasting.Modifier == nil || *action.Spellcasting.Modifier != 0 || action.Spellcasting.ComponentsRequired == nil || len(*action.Spellcasting.ComponentsRequired) != 0 {
		t.Fatalf("spellcasting = %+v, want present zero modifier and empty components", action.Spellcasting)
	}
	encoded, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	var shape map[string]any
	if err := json.Unmarshal(encoded, &shape); err != nil {
		t.Fatal(err)
	}
	spellcasting := shape["actions"].([]any)[0].(map[string]any)["spellcasting"].(map[string]any)
	if components, ok := spellcasting["components_required"].([]any); !ok || len(components) != 0 || spellcasting["modifier"] != float64(0) {
		t.Fatalf("JSON spellcasting shape = %v, want empty components and zero modifier", spellcasting)
	}
}

func TestTypedMonsterCoversEveryPublishedSourceRecord(t *testing.T) {
	files, err := filepath.Glob("../../data/srd/*/*/5e-SRD-Monsters.json")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 4 {
		t.Fatalf("monster source files = %d, want four edition/language catalogs", len(files))
	}
	for _, filename := range files {
		content, err := os.ReadFile(filename)
		if err != nil {
			t.Fatal(err)
		}
		var records []map[string]any
		if err := json.Unmarshal(content, &records); err != nil {
			t.Fatalf("decode %s: %v", filename, err)
		}
		for _, source := range records {
			slug, _ := source["slug"].(string)
			normalized := normalizeMonsterSource(source)
			encoded, err := json.Marshal(normalized)
			if err != nil {
				t.Fatal(err)
			}
			var bsonDocument bson.D
			if err := bson.UnmarshalExtJSON(encoded, false, &bsonDocument); err != nil {
				t.Fatalf("encode normalized source %s: %v", slug, err)
			}
			var got Monster
			if err := bson.Unmarshal(mustBSONValue(t, bsonDocument), &got); err != nil {
				t.Fatalf("decode typed monster %s: %v", slug, err)
			}
			actualJSON, err := json.Marshal(got)
			if err != nil {
				t.Fatalf("marshal typed monster %s: %v", slug, err)
			}
			var expected map[string]any
			var actual any
			if err := json.Unmarshal(encoded, &expected); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(actualJSON, &actual); err != nil {
				t.Fatal(err)
			}
			hp := map[string]any{"value": expected["hit_points"], "dice": expected["hit_dice"]}
			if roll, ok := expected["hit_points_roll"]; ok {
				hp["roll"] = roll
			}
			expected["hit_points"] = hp
			delete(expected, "hit_dice")
			delete(expected, "hit_points_roll")
			scores := make(map[string]any)
			for _, ability := range []string{"strength", "dexterity", "constitution", "intelligence", "wisdom", "charisma"} {
				scores[ability] = expected[ability]
				delete(expected, ability)
			}
			expected["ability_scores"] = scores
			expectMonsterParagraphs(expected)
			if path := firstMonsterDifference(expected, actual, ""); path != "" {
				t.Fatalf("%s %s differs at %s", filename, slug, path)
			}
		}
	}
}

func expectMonsterParagraphs(value any) {
	switch fields := value.(type) {
	case map[string]any:
		for key, child := range fields {
			if text, ok := child.(string); key == "description" && ok {
				fields[key] = []any{text}
			} else {
				expectMonsterParagraphs(child)
			}
		}
	case []any:
		for _, child := range fields {
			expectMonsterParagraphs(child)
		}
	}
}

func normalizeMonsterSource(value any) any {
	switch fields := value.(type) {
	case map[string]any:
		result := make(map[string]any, len(fields))
		for key, child := range fields {
			if key == "url" || key == "class_levels" || key == "from_pdf" || key == "id" || key == "action_id" || key == "spell_slug" {
				continue
			}
			if key == "image_asset" {
				key = "image"
				kind, name, _ := strings.Cut(child.(string), ":")
				child = "/api/images/" + kind + "/" + name + ".png"
			}
			if key == "desc" {
				key = "description"
			}
			result[key] = normalizeMonsterSource(child)
		}
		return result
	case []any:
		result := make([]any, len(fields))
		for i, child := range fields {
			result[i] = normalizeMonsterSource(child)
		}
		return result
	default:
		return value
	}
}

func mustBSONValue(t *testing.T, document bson.D) []byte {
	t.Helper()
	encoded, err := bson.Marshal(document)
	if err != nil {
		t.Fatal(err)
	}
	return encoded
}

func firstMonsterDifference(expected, actual any, path string) string {
	expectedMap, expectedIsMap := expected.(map[string]any)
	actualMap, actualIsMap := actual.(map[string]any)
	if expectedIsMap && actualIsMap {
		keys := make([]string, 0, len(expectedMap)+len(actualMap))
		seen := make(map[string]bool)
		for key := range expectedMap {
			seen[key] = true
			keys = append(keys, key)
		}
		for key := range actualMap {
			if !seen[key] {
				keys = append(keys, key)
			}
		}
		sort.Strings(keys)
		for _, key := range keys {
			childPath := path + "." + key
			expectedValue, expectedOK := expectedMap[key]
			actualValue, actualOK := actualMap[key]
			if !expectedOK || !actualOK {
				return childPath
			}
			if difference := firstMonsterDifference(expectedValue, actualValue, childPath); difference != "" {
				return difference
			}
		}
		return ""
	}
	expectedArray, expectedIsArray := expected.([]any)
	actualArray, actualIsArray := actual.([]any)
	if expectedIsArray && actualIsArray {
		if len(expectedArray) != len(actualArray) {
			return path + " (length)"
		}
		for i := range expectedArray {
			if difference := firstMonsterDifference(expectedArray[i], actualArray[i], path+"["+strconv.Itoa(i)+"]"); difference != "" {
				return difference
			}
		}
		return ""
	}
	if !reflect.DeepEqual(expected, actual) {
		return path
	}
	return ""
}
