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

func TestPoisonAndIceKnife(t *testing.T) {
	p := Project("5.5e", "en", "poisons", map[string]any{"slug": "purple-worm-poison"})
	if len(p.Events) != 1 || p.Events[0].Check.GetSave().Dc.GetFixed() != 21 || p.Events[0].Effects[0].GetDamage().Amount.GetDice().Terms[0].Count != 10 {
		t.Fatalf("missing poison outcome: %v", p)
	}
	s := Project("5.5e", "en", "spells", map[string]any{"slug": "ice-knife"})
	if len(s.Events) != 2 || s.Events[0].Check.GetAttack() == nil || s.Events[1].Check.GetSave() == nil || s.Events[1].Effects[0].GetDamage().Type != "cold" {
		t.Fatalf("missing independent damage: %v", s)
	}
}
