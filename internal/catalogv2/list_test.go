package catalogv2

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/catalog/v2"
	"github.com/prodzombie/quintaedizione.api/internal/cataloglanguage"
)

func sourceRecords(t *testing.T, edition, kind, file string, slugs ...string) []Record {
	t.Helper()
	var rows []Record
	for _, lang := range []string{"en", "it"} {
		data, err := os.ReadFile("../../data/srd/" + edition + "/" + lang + "/5e-SRD-" + file + ".json")
		if err != nil {
			t.Fatal(err)
		}
		var entries []map[string]any
		if err := json.Unmarshal(data, &entries); err != nil {
			t.Fatal(err)
		}
		for _, entry := range entries {
			for _, slug := range slugs {
				if entry["slug"] == slug {
					rows = append(rows, Record{Kind: kind, Slug: slug, Language: lang, Data: entry})
				}
			}
		}
	}
	return rows
}

func TestListFilterCodesAcrossLanguages(t *testing.T) {
	for _, edition := range []string{"5e", "5.5e"} {
		t.Run(edition, func(t *testing.T) {
			rows := sourceRecords(t, edition, "monsters", "Monsters", "adult-black-dragon")
			rows = append(rows, sourceRecords(t, edition, "magic-items", "Magic-Items", "adamantine-armor", "amulet-of-health")...)
			rows = append(rows, sourceRecords(t, edition, "equipment", "Equipment", "dagger")...)
			rows = append(rows, sourceRecords(t, edition, "spells", "Spells", "fireball", "shield")...)
			for _, lang := range []string{"en", "it"} {
				rows = append(rows, Record{Kind: "magic-items", Slug: "unknown", Language: lang, Data: map[string]any{"slug": "unknown"}})
			}
			s := New(edition, func(context.Context) ([]Record, error) { return rows, nil }, nil)
			for _, tc := range []struct {
				kind               string
				filters            *pb.Filters
				slug, field, value string
			}{
				{"monsters", &pb.Filters{Size: []string{"huge"}, Type: []string{"dragon"}}, "adult-black-dragon", "size", "huge"},
				{"magic-items", &pb.Filters{RequiresAttunement: []bool{false}}, "adamantine-armor", "requires_attunement", "false"},
				{"magic-items", &pb.Filters{RequiresAttunement: []bool{true}, Rarity: []string{"rare"}}, "amulet-of-health", "rarity", "rare"},
				{"equipment", &pb.Filters{Category: []string{"simple-melee-weapons"}}, "dagger", "category", "simple-melee-weapons"},
				{"spells", &pb.Filters{CastingTime: []string{"action"}}, "fireball", "casting_time", "action"},
				{"spells", &pb.Filters{CastingTime: []string{"reaction"}}, "shield", "casting_time", "reaction"},
			} {
				for _, lang := range []string{"en", "it"} {
					ctx := cataloglanguage.WithLanguage(t.Context(), lang)
					got, err := s.List(ctx, &pb.ListRequest{Kind: tc.kind, Filters: tc.filters})
					if err != nil || len(got.GetItems()) != 1 || got.Items[0].Reference.Slug != tc.slug {
						t.Errorf("%s %s %v = %v, %v", lang, tc.kind, tc.filters, got, err)
						continue
					}
					if count := facetCount(got, tc.field, tc.value); count != 1 {
						t.Errorf("%s %s %s facet = %d", lang, tc.kind, tc.value, count)
					}
					if tc.kind == "magic-items" {
						item := got.Items[0].GetMagicItem()
						if item.RequiresAttunement == nil || *item.RequiresAttunement != tc.filters.RequiresAttunement[0] {
							t.Errorf("%s item summary = %v", lang, item)
						}
					}
					if tc.kind == "monsters" && lang == "it" && (got.Items[0].Name != "Drago nero adulto" || got.Items[0].GetMonster().Size != "huge") {
						t.Errorf("localized monster summary = %v", got.Items[0])
					}
				}
			}
		})
	}
}

func facetCount(response *pb.ListResponse, field, value string) int32 {
	for _, facet := range response.GetFilterCounts() {
		if facet.Field == field && facet.Value == value {
			return facet.Count
		}
	}
	return 0
}

func TestListCombatFacetsRespectSameEventFilters(t *testing.T) {
	rows := []Record{
		{Kind: "spells", Slug: "mixed", Language: "en", Data: map[string]any{"name": "Mixed"}},
		{Kind: "spells", Slug: "unknown", Language: "en", Data: map[string]any{"name": "Unknown"}},
	}
	event := func(ability, damageType, success string) *pb.Event {
		return &pb.Event{
			Check:   &pb.Check{Check: &pb.Check_Save{Save: &pb.Save{Ability: ability}}},
			Effects: []*pb.Effect{{Effect: &pb.Effect_Damage{Damage: &pb.Damage{Type: damageType}}, Success: success}},
		}
	}
	s := New("5e", func(context.Context) ([]Record, error) { return rows, nil }, func(_ context.Context, r *pb.CatalogResource) error {
		if r.Reference.Slug == "mixed" {
			r.Mechanics.Events = []*pb.Event{event("dex", "fire", "half"), event("wis", "poison", "none")}
		} else {
			r.Mechanics.Events = []*pb.Event{event("dex", "fire", "")}
		}
		return nil
	})
	result, err := s.List(t.Context(), &pb.ListRequest{Kind: "spells", Filters: &pb.Filters{DamageType: []string{"fire"}}})
	if err != nil || result.GetTotalCount() != 2 {
		t.Fatalf("fire list = %v, %v", result, err)
	}
	for _, tc := range []struct {
		field, value string
		count        int32
	}{
		{"saving_throw_ability", "dex", 2},
		{"saving_throw_ability", "wis", 0},
		{"half_on_save", "true", 1},
		{"half_on_save", "false", 0},
	} {
		if got := facetCount(result, tc.field, tc.value); got != tc.count {
			t.Errorf("%s=%s count %d, want %d", tc.field, tc.value, got, tc.count)
		}
	}
	no := false
	result, err = s.List(t.Context(), &pb.ListRequest{Kind: "spells", Filters: &pb.Filters{HalfOnSave: &no}})
	if err != nil || result.GetTotalCount() != 1 || facetCount(result, "damage_type", "poison") != 1 || facetCount(result, "damage_type", "fire") != 0 {
		t.Errorf("half_on_save=false = %v, %v", result, err)
	}
}

func TestEquipmentMeasurementsRetainLocalWeightsAndCanonicalCurrency(t *testing.T) {
	rows := sourceRecords(t, "5.5e", "equipment", "Equipment", "chariot")
	s := New("5.5e", func(context.Context) ([]Record, error) { return rows, nil }, nil)
	for _, tc := range []struct {
		lang, unit string
		weight     float64
	}{{"it", "kg", 50}, {"en", "lb", 100}} {
		got, err := s.Get(cataloglanguage.WithLanguage(t.Context(), tc.lang), &pb.GetRequest{Reference: &pb.Reference{Kind: "equipment", Slug: "chariot"}})
		if err != nil {
			t.Fatal(err)
		}
		e := got.Resource.Mechanics.Equipment
		if e.Weight.Unit != tc.unit || e.Weight.Quantity != tc.weight || e.Cost.Unit != "gp" {
			t.Errorf("%s equipment = %v", tc.lang, e)
		}
	}
}

func TestDragonBreathChoiceCombatFilters(t *testing.T) {
	rows := sourceRecords(t, "5e", "monsters", "Monsters", "adult-gold-dragon")
	s := New("5e", func(context.Context) ([]Record, error) { return rows, nil }, nil)
	for _, loc := range []string{"en", "it"} {
		ctx := cataloglanguage.WithLanguage(t.Context(), loc)
		result, err := s.List(ctx, &pb.ListRequest{Kind: "monsters", Filters: &pb.Filters{DamageType: []string{"fire"}}})
		if err != nil || result.GetTotalCount() != 1 || facetCount(result, "saving_throw_ability", "dex") != 1 || facetCount(result, "saving_throw_ability", "str") != 0 || facetCount(result, "half_on_save", "true") != 1 {
			t.Fatalf("%s fire = %v, %v", loc, result, err)
		}
		result, err = s.List(ctx, &pb.ListRequest{Kind: "monsters", Filters: &pb.Filters{SavingThrowAbility: []string{"str"}}})
		if err != nil || result.GetTotalCount() != 1 || facetCount(result, "damage_type", "fire") != 0 {
			t.Fatalf("%s str = %v, %v", loc, result, err)
		}
		result, err = s.List(ctx, &pb.ListRequest{Kind: "monsters", Filters: &pb.Filters{SavingThrowAbility: []string{"str"}, DamageType: []string{"fire"}}})
		if err != nil || result.GetTotalCount() != 0 {
			t.Fatalf("%s str/fire = %v, %v", loc, result, err)
		}
	}
}

func TestMonsterWeaponChoiceCombatFilters(t *testing.T) {
	rows := sourceRecords(t, "5e", "monsters", "Monsters", "guard")
	s := New("5e", func(context.Context) ([]Record, error) { return rows, nil }, nil)
	for _, loc := range []string{"en", "it"} {
		ctx := cataloglanguage.WithLanguage(t.Context(), loc)
		result, err := s.List(ctx, &pb.ListRequest{Kind: "monsters", Filters: &pb.Filters{DamageType: []string{"piercing"}}})
		if err != nil || result.GetTotalCount() != 1 || facetCount(result, "damage_type", "piercing") != 1 || facetCount(result, "half_on_save", "true") != 0 {
			t.Fatalf("%s piercing = %v, %v", loc, result, err)
		}
		result, err = s.List(ctx, &pb.ListRequest{Kind: "monsters", Filters: &pb.Filters{DamageType: []string{"piercing"}, SavingThrowAbility: []string{"dex"}}})
		if err != nil || result.GetTotalCount() != 0 {
			t.Fatalf("%s piercing/dex = %v, %v", loc, result, err)
		}
	}
}
