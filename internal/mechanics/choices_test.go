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

func TestSpeciesSizeOptions(t *testing.T) {
	for _, language := range []string{"en", "it"} {
		count := 0
		for _, record := range catalogRecords(t, "5.5e", language, "Species") {
			if record["size_options"] == nil {
				continue
			}
			count++
			m := Project("5.5e", "species", record)
			found := false
			for _, c := range m.Choices {
				if c.Id != "size_options-1" {
					continue
				}
				found = true
				if c.Count != 1 || len(c.Options) != 2 || c.Options[0].Note != "small" || c.Options[1].Note != "medium" {
					t.Fatalf("%s %s: invalid size choice: %v", language, slug(record), c)
				}
			}
			if !found {
				t.Fatalf("%s %s: no size choice", language, slug(record))
			}
		}
		if count != 2 {
			t.Fatalf("%s size choices checked = %d", language, count)
		}
	}
}

func TestRangerCategoryChoices(t *testing.T) {
	for _, language := range []string{"en", "it"} {
		count := 0
		for _, record := range catalogRecords(t, "5e", language, "Features") {
			for key, raw := range obj(record["feature_specific"]) {
				o := obj(raw)
				if str(o["type"]) != "string" {
					continue
				}
				count++
				wanted := arr(obj(o["from"])["options"])
				m := Project("5e", "features", record)
				found := false
				for _, c := range m.Choices {
					if c.Id != key+"-1" {
						continue
					}
					found = true
					if c.Count != 1 || len(c.Options) != len(wanted) {
						t.Fatalf("%s %s: incomplete options: %v", language, slug(record), c)
					}
					for i, option := range wanted {
						if c.Options[i].Note != str(option) {
							t.Fatalf("%s %s: missing option %v", language, slug(record), option)
						}
					}
				}
				if !found {
					t.Fatalf("%s %s: no category choice", language, slug(record))
				}
			}
		}
		if count != 6 {
			t.Fatalf("%s ranger choices checked = %d", language, count)
		}
	}
}
