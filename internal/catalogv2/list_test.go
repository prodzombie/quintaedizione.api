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
