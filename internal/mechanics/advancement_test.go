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
