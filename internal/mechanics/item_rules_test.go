package mechanics

import (
	"encoding/json"
	"os"
	"testing"
)

func TestEveryMagicItemHasAnOutcome(t *testing.T) {
	for _, edition := range []string{"5e", "5.5e"} {
		data, err := os.ReadFile("../../data/srd/" + edition + "/en/5e-SRD-Magic-Items.json")
		if err != nil {
			t.Fatal(err)
		}
		var items []map[string]any
		if err := json.Unmarshal(data, &items); err != nil {
			t.Fatal(err)
		}
		for _, item := range items {
			m := Project(edition, "magic-items", item)
			if len(m.Grants)+len(m.Events)+len(m.Actions)+len(m.Choices)+len(m.Modifiers) == 0 {
				t.Errorf("%s %s has no outcome", edition, item["slug"])
			}
		}
	}
}

func TestBottleOutcomesByEdition(t *testing.T) {
	for _, tc := range []struct {
		edition       string
		sides, wishes int32
	}{{"5e", 100, 3}, {"5.5e", 10, 1}} {
		m := Project(tc.edition, "magic-items", map[string]any{"slug": "efreeti-bottle"})
		ch := m.Actions[0].Choices[0]
		if ch.Timing != "random" || ch.Roll.Terms[0].Sides != tc.sides || len(ch.Options) != 3 {
			t.Fatalf("%s first opening = %v", tc.edition, ch)
		}
		wish := ch.Options[2]
		if wish.Results[len(wish.Results)-1] != tc.sides || wish.Effects[0].GetRule().References[0].Slug != "efreeti" {
			t.Fatalf("%s wish = %v", tc.edition, wish)
		}
		var count int32
		for _, p := range wish.Effects[0].GetRule().Parameters {
			if p.Statistic == "wishes" {
				count = p.Value.GetFixed()
			}
		}
		if count != tc.wishes {
			t.Errorf("%s wishes = %d, want %d", tc.edition, count, tc.wishes)
		}
	}
}
