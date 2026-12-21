package mechanics

import "testing"

func TestGrapplerScoreRequirements(t *testing.T) {
	for _, language := range []string{"en", "it"} {
		for _, record := range catalogRecords(t, "5.5e", language, "Feats") {
			if slug(record) != "grappler" {
				continue
			}
			m := Project("5.5e", "feats", record)
			if len(m.Requirements) != 2 || len(m.Choices) != 0 || len(m.Modifiers) != 0 {
				t.Fatalf("%s: expected level and either score requirements: %v", language, m)
			}
			level := m.Requirements[0].GetStatistic()
			if level.GetStatistic() != "character_level" || level.GetComparison() != "at_least" || level.GetValue().GetFixed() != 4 {
				t.Fatalf("%s: level prerequisite: %v", language, level)
			}
			alternatives := m.Requirements[1].GetAny().GetRequirements()
			if len(alternatives) != 2 {
				t.Fatalf("%s: alternatives: %v", language, alternatives)
			}
			for i, ability := range []string{"str", "dex"} {
				r := alternatives[i].GetStatistic()
				if r.GetStatistic() != ability || r.GetComparison() != "at_least" || r.GetValue().GetFixed() != 13 {
					t.Fatalf("%s: score prerequisite: %v", language, r)
				}
			}
		}
	}
}

func TestNamedFeatureRequirements(t *testing.T) {
	for _, language := range []string{"en", "it"} {
		features := map[string]bool{}
		for _, record := range catalogRecords(t, "5.5e", language, "Features") {
			features[str(record["name"])] = true
		}
		count := 0
		for _, record := range catalogRecords(t, "5.5e", language, "Feats") {
			name := str(obj(record["prerequisites"])["feature_named"])
			if name == "" {
				continue
			}
			count++
			if !features[name] {
				t.Fatalf("%s %s: missing feature title %q", language, slug(record), name)
			}
			want := "feature_named.fighting_style"
			if slug(record) == "boon-of-spell-recall" {
				want = "feature_named.spellcasting"
			}
			m := Project("5.5e", "feats", record)
			found := false
			for _, r := range m.Requirements {
				if r.GetCondition() == want {
					found = true
				}
			}
			if !found {
				t.Fatalf("%s %s: expected %s: %v", language, slug(record), want, m.Requirements)
			}
		}
		if count != 5 {
			t.Fatalf("%s named prerequisites checked = %d", language, count)
		}
	}
}
