package mechanics

import (
	"testing"
)

func TestWallOfIceEvents(t *testing.T) {
	m := Project("5e", "en", "spells", map[string]any{"slug": "wall-of-ice", "level": 6.0})
	if len(m.Events) != 2 || m.Events[0].Check.GetSave().Ability != "dex" || m.Events[1].Check.GetSave().Ability != "con" || m.Events[1].Effects[0].GetDamage().Amount.GetProgression().Thresholds[0].Value.GetDice().Terms[0].Count != 5 {
		t.Fatalf("unpaired wall effects: %v", m)
	}
}
