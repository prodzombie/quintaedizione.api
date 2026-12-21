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
