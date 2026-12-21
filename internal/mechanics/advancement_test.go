package mechanics

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	v2 "github.com/prodzombie/quintaedizione.api/api/proto/catalog/v2"
)

func catalogRecords(t *testing.T, edition, language, kind string) []object {
	t.Helper()
	path := filepath.Join("..", "..", "data", "srd", edition, language, "5e-SRD-"+kind+".json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var records []object
	if err := json.Unmarshal(data, &records); err != nil {
		t.Fatal(err)
	}
	return records
}

func recordsBySlug(t *testing.T, edition, locale, kind string) map[string]object {
	t.Helper()
	catalog := make(map[string]object)
	for _, row := range catalogRecords(t, edition, locale, kind) {
		catalog[slug(row)] = row
	}
	return catalog
}

func TestSubclassSpecificAdvancement(t *testing.T) {
	for _, language := range []string{"en", "it"} {
		count := 0
		for _, record := range catalogRecords(t, "5e", language, "Levels") {
			for id, raw := range obj(record["subclass_specific"]) {
				count++
				m := Project("5e", "levels", record)
				var p *v2.Progression
				for _, s := range m.Series {
					if s.Id == id {
						p = s.Progression
					}
				}
				if p == nil || !p.Exact || p.Axis != "class_level" || len(p.Thresholds) != 1 || p.Thresholds[0].Level != integer(record["level"]) {
					t.Fatalf("%s %s: missing %s progression: %v", language, slug(record), id, m.Series)
				}
				v := p.Thresholds[0].Value
				if id == "aura_range" {
					if v.GetMeasure().GetUnit() != "ft" || v.GetMeasure().GetQuantity() != float64(integer(raw)) {
						t.Fatalf("%s %s: wrong aura range: %v", language, slug(record), v)
					}
				} else if v.GetFixed() != integer(raw) {
					t.Fatalf("%s %s: wrong progression value: %v", language, slug(record), v)
				}
			}
		}
		if count != 7 {
			t.Fatalf("%s subclass-specific values checked = %d", language, count)
		}
	}
}

func TestInvocationLevelPrerequisites(t *testing.T) {
	for _, language := range []string{"en", "it"} {
		count := 0
		for _, record := range catalogRecords(t, "5e", language, "Features") {
			for _, p := range objects(record["prerequisites"]) {
				if str(p["type"]) != "level" {
					continue
				}
				count++
				m := Project("5e", "features", record)
				found := false
				for _, req := range m.Requirements {
					s := req.GetStatistic()
					if s.GetStatistic() == "class_level" && s.GetComparison() == "at_least" && s.GetValue().GetFixed() == integer(p["level"]) {
						found = true
					}
				}
				if !found {
					t.Fatalf("%s %s: missing invocation requirement: %v", language, slug(record), m.Requirements)
				}
			}
		}
		if count != 16 {
			t.Fatalf("%s invocation level requirements checked = %d", language, count)
		}
	}
}

func TestSubclassSpellAvailability(t *testing.T) {
	for _, language := range []string{"en", "it"} {
		indices := map[string]map[string]bool{}
		for kind, file := range map[string]string{"spells": "Spells", "levels": "Levels", "features": "Features"} {
			indices[kind] = map[string]bool{}
			for _, record := range catalogRecords(t, "5e", language, file) {
				indices[kind][slug(record)] = true
			}
		}
		count := 0
		for _, record := range catalogRecords(t, "5e", language, "Subclasses") {
			spells := objects(record["spells"])
			if len(spells) == 0 {
				continue
			}
			m := Project("5e", "subclasses", record)
			var grants []*v2.Grant
			for _, g := range m.Grants {
				if g.GetCast() != nil {
					grants = append(grants, g)
				}
			}
			if len(grants) != len(spells) {
				t.Fatalf("%s %s: spell grants = %d, want %d", language, slug(record), len(grants), len(spells))
			}
			for i, spell := range spells {
				count++
				cast := grants[i].GetCast()
				if cast.Mode != "available" || cast.Spell.GetKind() != "spells" || cast.Spell.GetSlug() != refSlug(spell["spell"]) || !indices["spells"][cast.Spell.GetSlug()] {
					t.Fatalf("%s %s: unresolved available spell: %v", language, slug(record), cast)
				}
				prerequisites := objects(spell["prerequisites"])
				reqs := []*v2.Requirement{grants[i].Requirement}
				if len(prerequisites) > 1 {
					reqs = grants[i].Requirement.GetAll().GetRequirements()
				}
				if len(reqs) != len(prerequisites) {
					t.Fatalf("%s %s: missing spell prerequisites: %v", language, slug(record), grants[i])
				}
				for j, p := range prerequisites {
					r := reqs[j].GetPossession()
					kind := str(p["type"]) + "s"
					if r.GetKind() != kind || r.GetSlug() != slug(p) || !indices[kind][r.GetSlug()] {
						t.Fatalf("%s %s: unresolved spell prerequisite: %v", language, slug(record), r)
					}
				}
			}
		}
		if count != 85 {
			t.Fatalf("%s subclass spell entries checked = %d", language, count)
		}
	}
}
