package outbound

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/prodzombie/quintaedizione.api/internal/classes"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
)

func TestDecodeClassTypedSRDFields(t *testing.T) {
	document := bson.M{
		"slug": "fighter", "edition": "5.5e", "language": "en",
		"data": bson.M{
			"name": "Fighter", "hit_die": 10,
			"saving_throws": bson.A{bson.M{"slug": "str", "name": "STR"}},
			"proficiencies": bson.A{bson.M{"slug": "simple-weapons", "name": "Simple Weapons"}},
			"proficiency_choices": bson.A{bson.M{
				"desc": "Choose two skills", "choose": 2, "type": "proficiencies",
				"from": bson.M{"option_set_type": "options_array", "options": bson.A{
					bson.M{"option_type": "reference", "item": bson.M{"slug": "skill-athletics", "name": "Athletics"}},
				}},
			}},
			"starting_equipment_options": bson.A{bson.M{
				"desc": "Choose money", "choose": 1, "type": "equipment",
				"from": bson.M{"option_set_type": "options_array", "options": bson.A{
					bson.M{"option_type": "multiple", "items": bson.A{
						bson.M{"option_type": "money", "count": 75, "unit": "gp"},
					}},
				}},
			}},
			"multi_classing": bson.M{
				"prerequisite_options": bson.M{
					"type": "ability-scores", "choose": 1,
					"from": bson.M{"option_set_type": "options_array", "options": bson.A{
						bson.M{"option_type": "score_prerequisite", "ability_score": bson.M{"slug": "str", "name": "STR"}, "minimum_score": 13},
					}},
				},
			},
			"spellcasting": bson.M{
				"level": 1, "spellcasting_ability": bson.M{"slug": "int", "name": "INT"},
				"info": bson.A{bson.M{"name": "Cantrips", "desc": bson.A{"Choose cantrips."}}},
			},
		},
	}
	encoded, err := bson.Marshal(document)
	if err != nil {
		t.Fatalf("encode normalized class: %v", err)
	}
	var record platformmongo.Envelope[mongoClassData]
	if err := bson.Unmarshal(encoded, &record); err != nil {
		t.Fatalf("decode normalized class: %v", err)
	}
	got := decodeClass(record)
	if got.Slug != "fighter" || got.Name != "Fighter" || got.HitDie != 10 {
		t.Fatalf("class identity = %+v", got)
	}
	if got.SavingThrows == nil || !reflect.DeepEqual(*got.SavingThrows, []classes.Reference{{Slug: "str", Name: "STR"}}) {
		t.Errorf("saving throws = %+v", got.SavingThrows)
	}
	choice := (*got.ProficiencyChoices)[0]
	if choice.Choose != 2 || (*choice.From.Options)[0].Item.Slug != "skill-athletics" {
		t.Errorf("proficiency choice = %+v", choice)
	}
	option := (*got.StartingEquipmentOptions)[0].From.Options
	if option == nil || len(*option) == 0 {
		t.Fatalf("starting equipment options = %+v", got.StartingEquipmentOptions)
	}
	multiple := (*option)[0]
	if multiple.Type != "multiple" || multiple.Items == nil || (*multiple.Items)[0].Count != 75 || (*multiple.Items)[0].Unit != "gp" {
		t.Errorf("starting equipment option = %+v", multiple)
	}
	score := (*got.MultiClassing.PrerequisiteOptions.From.Options)[0]
	if score.AbilityScore == nil || score.AbilityScore.Slug != "str" || score.MinimumScore != 13 {
		t.Errorf("multiclass score prerequisite = %+v", score)
	}
	if got.Spellcasting.Ability.Slug != "int" || got.Spellcasting.Info == nil || (*got.Spellcasting.Info)[0].Description[0] != "Choose cantrips." {
		t.Errorf("spellcasting = %+v", got.Spellcasting)
	}
}

func TestDecodeLevelRageScaleFields(t *testing.T) {
	encoded, err := bson.Marshal(bson.M{
		"level":          int32(2),
		"class_specific": bson.M{"rage_count": int32(2), "rage_damage_bonus": int32(2)},
	})
	if err != nil {
		t.Fatalf("encode level: %v", err)
	}
	var level mongoLevelData
	if err := bson.Unmarshal(encoded, &level); err != nil {
		t.Fatalf("decode level: %v", err)
	}
	if level.Number != 2 || level.ClassSpecific.RageCount == nil || *level.ClassSpecific.RageCount != 2 || level.ClassSpecific.RageDamageBonus == nil || *level.ClassSpecific.RageDamageBonus != 2 {
		t.Fatalf("decoded Rage values = %+v, want count 2 and damage bonus 2", level)
	}
}

func TestDecodeSubclassTypedSpellGrants(t *testing.T) {
	document := bson.M{
		"slug": "life", "edition": "5e", "language": "en",
		"data": bson.M{
			"name": "Life Domain", "class": bson.M{"slug": "cleric", "name": "Cleric"},
			"spells": bson.A{bson.M{
				"prerequisites": bson.A{bson.M{"slug": "cleric-1", "type": "level", "name": "Cleric 1"}},
				"spell":         bson.M{"slug": "bless", "name": "Bless"},
			}},
		},
	}
	encoded, err := bson.Marshal(document)
	if err != nil {
		t.Fatalf("encode normalized subclass: %v", err)
	}
	var record platformmongo.Envelope[mongoSubclassData]
	if err := bson.Unmarshal(encoded, &record); err != nil {
		t.Fatalf("decode normalized subclass: %v", err)
	}
	got := decodeSubclass(record)
	if got.Class.Slug != "cleric" || got.Spells == nil || len(*got.Spells) != 1 || (*got.Spells)[0].Spell.Slug != "bless" {
		t.Fatalf("typed subclass fields = %+v", got.SubclassFields)
	}
	prerequisite := (*got.Spells)[0].Prerequisites
	if prerequisite == nil || len(*prerequisite) == 0 {
		t.Fatalf("spell prerequisites = %+v", prerequisite)
	}
	if (*prerequisite)[0].Slug != "cleric-1" || (*prerequisite)[0].Type != "level" {
		t.Errorf("spell prerequisite = %+v", *prerequisite)
	}
}

func TestTypedMongoFieldsCoverClassAndSubclassCorpora(t *testing.T) {
	for _, edition := range []string{"5e", "5.5e"} {
		t.Run(edition, func(t *testing.T) {
			classRecords := loadSourceCorpus(t, edition, "5e-SRD-Classes.json")
			for _, source := range classRecords {
				normalized := normalizeSourceRecord(source)
				data := normalized.(map[string]any)
				record := decodeClassRecord(t, data)
				encoded, err := json.Marshal(record.ClassFields)
				if err != nil {
					t.Fatalf("encode typed class fields for %v: %v", data["slug"], err)
				}
				var fields map[string]any
				if err := json.Unmarshal(encoded, &fields); err != nil {
					t.Fatalf("decode typed class fields for %v: %v", data["slug"], err)
				}
				assertTypedSourceKeys(t, data, fields, "slug", "name", "hit_die", "spell_list_declared")
			}

			subclassRecords := loadSourceCorpus(t, edition, "5e-SRD-Subclasses.json")
			for _, source := range subclassRecords {
				normalized := normalizeSourceRecord(source)
				data := normalized.(map[string]any)
				record := decodeSubclassRecord(t, data)
				encoded, err := json.Marshal(record.SubclassFields)
				if err != nil {
					t.Fatalf("encode typed subclass fields for %v: %v", data["slug"], err)
				}
				var fields map[string]any
				if err := json.Unmarshal(encoded, &fields); err != nil {
					t.Fatalf("decode typed subclass fields for %v: %v", data["slug"], err)
				}
				assertTypedSourceKeys(t, data, fields, "slug", "name")
			}
		})
	}
}

func loadSourceCorpus(t *testing.T, edition, filename string) []map[string]any {
	t.Helper()
	path := filepath.Join("../../../data/srd", edition, "en", filename)
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	var records []map[string]any
	if err := json.Unmarshal(content, &records); err != nil {
		t.Fatalf("decode %s: %v", path, err)
	}
	return records
}

func normalizeSourceRecord(value any) any {
	switch value := value.(type) {
	case map[string]any:
		result := make(map[string]any, len(value))
		for key, item := range value {
			if key == "url" || key == "class_levels" {
				continue
			}
			if key == "index" {
				key = "slug"
			}
			result[key] = normalizeSourceRecord(item)
		}
		return result
	case []any:
		result := make([]any, len(value))
		for i, item := range value {
			result[i] = normalizeSourceRecord(item)
		}
		return result
	default:
		return value
	}
}

func decodeClassRecord(t *testing.T, data map[string]any) classes.Class {
	t.Helper()
	encoded, err := bson.Marshal(bson.M{"slug": data["slug"], "data": data})
	if err != nil {
		t.Fatalf("encode class record: %v", err)
	}
	var record platformmongo.Envelope[mongoClassData]
	if err := bson.Unmarshal(encoded, &record); err != nil {
		t.Fatalf("decode class record: %v", err)
	}
	return decodeClass(record)
}

func decodeSubclassRecord(t *testing.T, data map[string]any) classes.Subclass {
	t.Helper()
	encoded, err := bson.Marshal(bson.M{"slug": data["slug"], "data": data})
	if err != nil {
		t.Fatalf("encode subclass record: %v", err)
	}
	var record platformmongo.Envelope[mongoSubclassData]
	if err := bson.Unmarshal(encoded, &record); err != nil {
		t.Fatalf("decode subclass record: %v", err)
	}
	return decodeSubclass(record)
}

func assertTypedSourceKeys(t *testing.T, source, typed map[string]any, identity ...string) {
	t.Helper()
	ignored := make(map[string]struct{}, len(identity))
	for _, key := range identity {
		ignored[key] = struct{}{}
	}
	for key, value := range source {
		if _, ok := ignored[key]; ok {
			continue
		}
		if _, ok := typed[key]; !ok {
			t.Errorf("typed record for %v is missing source field %q", source["slug"], key)
			continue
		}
		if raw, ok := value.([]any); ok && len(raw) == 0 {
			if got, ok := typed[key].([]any); !ok || len(got) != 0 {
				t.Errorf("typed empty field %q = %v, want an empty array", key, typed[key])
			}
		}
	}
}

func TestMongoRepositoryGetByIDSelectsEdition(t *testing.T) {
	if testing.Short() {
		t.Skip("requires a MongoDB container")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	container, err := testcontainers.Run(ctx, "mongo:8.0",
		testcontainers.WithExposedPorts("27017/tcp"),
		testcontainers.WithWaitStrategy(wait.ForListeningPort("27017/tcp")))
	testcontainers.CleanupContainer(t, container)
	if err != nil {
		t.Fatal(err)
	}
	endpoint, err := container.Endpoint(ctx, "mongodb")
	if err != nil {
		t.Fatal(err)
	}
	client, err := platformmongo.Connect(ctx, endpoint)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = client.Disconnect(ctx)
	})
	db := client.Database("classes_test")

	const slug = "barbarian"
	fixtures := []struct {
		edition  string
		language string
		name     string
	}{
		{edition: "5e", language: "en", name: "Barbarian 5e"},
		{edition: "5.5e", language: "it", name: "Barbaro"},
		{edition: "5.5e", language: "en", name: "Barbarian 5.5e"},
	}
	for _, fixture := range fixtures {
		id, err := uuid.NewV7()
		if err != nil {
			t.Fatal(err)
		}
		_, err = db.Collection("classes").InsertOne(ctx, bson.M{
			"_id": id.String(), "edition": fixture.edition, "language": fixture.language, "slug": slug,
			"data": bson.M{"slug": slug, "name": fixture.name, "hit_die": 12},
		})
		if err != nil {
			t.Fatal(err)
		}
	}

	repo := NewMongoRepository(db, "5.5e")
	got, err := repo.GetByID(ctx, slug, "en")
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || got.Slug != slug || got.Name != "Barbarian 5.5e" ||
		got.HitDie != 12 {
		t.Fatalf("GetByID(%q) = %+v, want the English 5.5e class", slug, got)
	}
}

func TestReadClassLevelSpellSlots(t *testing.T) {
	for _, tc := range []struct {
		name            string
		source          bson.M
		slots           []int
		prepared, known bool
	}{
		{"2014 paladin, first level", bson.M{"spell_slots_level_1": 0, "spell_slots_level_2": 0, "spell_slots_level_3": 0, "spell_slots_level_4": 0, "spell_slots_level_5": 0}, []int{0, 0, 0, 0, 0}, false, false},
		{"2014 warlock", bson.M{"cantrips_known": 3, "spells_known": 8, "spell_slots_level_1": 0, "spell_slots_level_2": 0, "spell_slots_level_3": 0, "spell_slots_level_4": 2, "spell_slots_level_5": 0}, []int{0, 0, 0, 2, 0}, false, true},
		{"2024 wizard", bson.M{"prepared_spells": 25, "spell_slots_level_1": 4, "spell_slots_level_2": 3, "spell_slots_level_3": 3, "spell_slots_level_4": 3, "spell_slots_level_5": 3, "spell_slots_level_6": 2, "spell_slots_level_7": 2, "spell_slots_level_8": 1, "spell_slots_level_9": 1}, []int{4, 3, 3, 3, 3, 2, 2, 1, 1}, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data, err := bson.Marshal(bson.M{"level": 20, "prof_bonus": 6, "spellcasting": tc.source})
			if err != nil {
				t.Fatal(err)
			}
			var row mongoLevelData
			if err := bson.Unmarshal(data, &row); err != nil {
				t.Fatal(err)
			}
			got := row.references()
			if got.ProficiencyBonus != 6 || got.Spellcasting == nil || !reflect.DeepEqual(got.Spellcasting.Slots, tc.slots) || (got.Spellcasting.PreparedSpells != nil) != tc.prepared || (got.Spellcasting.SpellsKnown != nil) != tc.known {
				t.Fatalf("proficiency %+v, spellcasting %+v", got.ProficiencyBonus, got.Spellcasting)
			}
		})
	}
}
