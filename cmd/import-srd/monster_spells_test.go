package main

import (
	"os"
	"path"
	"slices"
	"strings"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/prodzombie/quintaedizione.api/internal/monsters"
)

func TestMonsterSpellReferences(t *testing.T) {
	for _, edition := range []string{"5e", "5.5e"} {
		t.Run(edition, func(t *testing.T) {
			en := importedSpellLinks(t, edition, "en")
			it := importedSpellLinks(t, edition, "it")
			if len(en) == 0 || !slices.Equal(en, it) {
				t.Fatal("expected the same monster and spell identifiers in both languages")
			}
			t.Logf("%d spell references per language", len(en))
		})
	}
}

func importedSpellLinks(t *testing.T, edition, language string) []string {
	t.Helper()
	spells := catalogItems(t, edition, language, "Spells")
	raw, err := os.ReadFile(path.Join("../../data/srd", edition, language, "5e-SRD-Monsters.json"))
	if err != nil {
		t.Fatal(err)
	}
	var records []bson.D
	if err := bson.UnmarshalExtJSON(raw, false, &records); err != nil {
		t.Fatal(err)
	}
	var links []string
	for _, source := range records {
		raw, err := bson.Marshal(normalizeSourceData(source, "monsters"))
		if err != nil {
			t.Fatal(err)
		}
		var monster monsters.Monster
		if err := bson.Unmarshal(raw, &monster); err != nil {
			t.Fatal(err)
		}
		for _, group := range []*[]monsters.Action{monster.SpecialAbilities, monster.Actions, monster.BonusActions, monster.Reactions, monster.LegendaryActions} {
			if group == nil {
				continue
			}
			for _, action := range *group {
				if action.Spellcasting == nil {
					continue
				}
				for _, spell := range action.Spellcasting.Spells {
					row, ok := spells[spell.Slug]
					if !ok || !strings.EqualFold(row["name"].(string), spell.Name) {
						t.Fatalf("%s/%s: spell %q has missing or inconsistent slug %q", language, monster.Slug, spell.Name, spell.Slug)
					}
					baseLevel := int32(row["level"].(float64))
					if spell.Level < baseLevel || (baseLevel == 0 && spell.Level != 0) {
						t.Errorf("%s/%s: spell %q at level %d, base level %d", language, monster.Slug, spell.Slug, spell.Level, baseLevel)
					}
					links = append(links, monster.Slug+"/"+spell.Slug)
				}
			}
		}
	}
	slices.Sort(links)
	return links
}

func TestMonsterSpellLinkFormat(t *testing.T) {
	for _, url := range []string{
		"/other/spells/light", "/api/2014/spells/light?foo=bar",
		"/api/2014/spells/", "/api/2014/monsters/light", "/api/2014/spells/../light",
	} {
		got := normalizeSourceData(bson.D{{Key: "url", Value: url}}, "monsters").(bson.D)
		if len(got) != 0 {
			t.Errorf("unexpected reference from %q: %v", url, got)
		}
	}
	for _, key := range []string{"slug", "index"} {
		ref := bson.D{{Key: "url", Value: "/api/2014/spells/light"}, {Key: key, Value: "daylight"}}
		got := normalizeSourceData(ref, "monsters").(bson.D)
		if len(got) != 1 || got[0].Key != "slug" || got[0].Value != "daylight" {
			t.Errorf("expected a single explicit identifier, got %v", got)
		}
	}
}
