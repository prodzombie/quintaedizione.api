package mechanics

import (
	v2 "github.com/prodzombie/quintaedizione.api/api/proto/catalog/v2"
	"google.golang.org/protobuf/encoding/protojson"
	"testing"
)

func TestItemPowerContract(t *testing.T) {
	var m v2.Mechanics
	err := protojson.Unmarshal([]byte(`{"base_equipment":{"kind":"equipment","slug":"plate-armor"},"actions":[{"id":"shell","events":[{"effects":[{"rule":{"kind":"protect","subject":"wearer","paragraphs":[3]},"duration":{"ends_when":["unequipped"]}}]}]}],"choices":[{"timing":"creation","options":[{"id":"cold"}]}]}`), &m)
	if err != nil {
		t.Fatal(err)
	}
	if m.BaseEquipment.Slug != "plate-armor" || m.Actions[0].Events[0].Effects[0].GetRule().Kind != "protect" || m.Choices[0].Timing != "creation" {
		t.Fatal(&m)
	}
}

func TestSpellRulePreservesSave(t *testing.T) {
	m := &v2.Mechanics{Events: []*v2.Event{{Id: "save-1", Note: "Quando entra", Partial: true}}}
	addRules(m, &v2.Mechanics{Events: []*v2.Event{{Id: "save-1", Effects: []*v2.Effect{{Effect: &v2.Effect_End{End: "spell"}}}}}})
	if len(m.Events) != 1 || m.Events[0].Note != "Quando entra" || m.Events[0].Effects[0].GetEnd() != "spell" || m.Events[0].Partial {
		t.Fatal(m)
	}
}

func TestArmorPowers(t *testing.T) {
	for _, ed := range []string{"5e", "5.5e"} {
		m := Project(ed, "magic-items", object{"slug": "armor-of-invulnerability"})
		want := 1
		if ed == "5.5e" {
			want = 3
		}
		if m.BaseEquipment.GetSlug() != "plate-armor" || len(m.Modifiers) != want || len(m.Actions) != 1 {
			t.Fatal(ed, m)
		}
		a := m.Actions[0]
		if a.Activation.Costs[0].Resource != m.Resources[0].Id || len(a.Events[0].Effects) != want || a.Events[0].Effects[0].Duration.Time.Quantity != 10 || a.Events[0].Effects[0].Duration.EndsWhen[0] != "unequipped" {
			t.Fatal(a)
		}
		eq := recordsBySlug(t, ed, "it", "Equipment")
		for _, r := range recordsBySlug(t, ed, "it", "Magic-Items") {
			m := Project(ed, "magic-items", r)
			if base := m.BaseEquipment; base != nil && eq[base.Slug] == nil {
				t.Errorf("%s %s base %v", ed, slug(r), base)
			}
			for _, c := range m.Choices {
				if c.Timing != "creation" {
					continue
				}
				seen := map[string]bool{}
				for _, o := range c.Options {
					if o.Id == "" || seen[o.Id] {
						t.Fatalf("%s invalid choice %v", slug(r), o)
					}
					seen[o.Id] = true
				}
			}
		}
	}
}

func TestOptionalSpellModes(t *testing.T) {
	for _, tc := range []struct{ ed, slug string }{{"5e", "arcanists-magic-aura"}, {"5e", "private-sanctum"}, {"5.5e", "private-sanctum"}} {
		c := Project(tc.ed, "spells", object{"slug": tc.slug}).Choices[0]
		if !c.UpTo || c.Count != int32(len(c.Options)) {
			t.Error(tc, c)
		}
	}
}
