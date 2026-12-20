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
	read := func(kind string, dest any) {
		t.Helper()
		raw, err := os.ReadFile(path.Join("../../data/srd", edition, language, "5e-SRD-"+kind+".json"))
		if err != nil {
			t.Fatal(err)
		}
		if err := bson.UnmarshalExtJSON(raw, false, dest); err != nil {
			t.Fatal(err)
		}
	}
	var spells []struct{ Index, Name string }
	read("Spells", &spells)
	names := make(map[string]string)
	for _, spell := range spells {
		names[spell.Index] = spell.Name
	}
	var records []bson.D
	read("Monsters", &records)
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
					if name, ok := names[spell.Slug]; !ok || !strings.EqualFold(name, spell.Name) {
						t.Fatalf("%s/%s: spell %q has missing or inconsistent slug %q", language, monster.Slug, spell.Name, spell.Slug)
					}
					links = append(links, monster.Slug+"/"+spell.Slug)
				}
			}
		}
	}
	slices.Sort(links)
	return links
}
