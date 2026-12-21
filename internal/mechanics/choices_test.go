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
