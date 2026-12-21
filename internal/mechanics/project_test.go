package mechanics

import (
	"testing"
)

func TestWallOfIceEvents(t *testing.T) {
	m := Project("5e", "spells", map[string]any{"slug": "wall-of-ice", "level": 6.0,
		"dc":                       map[string]any{"dc_type": map[string]any{"slug": "dex"}, "trigger": "Appears"},
		"additional_saving_throws": []any{map[string]any{"dc_type": map[string]any{"slug": "con"}, "trigger": "Crosses"}}})
	if len(m.Events) != 2 || m.Events[0].Note != "Appears" || m.Events[1].Note != "Crosses" || m.Events[0].Check.GetSave().Ability != "dex" || m.Events[1].Check.GetSave().Ability != "con" || m.Events[1].Effects[0].GetDamage().Amount.GetProgression().Thresholds[0].Value.GetDice().Terms[0].Count != 5 {
		t.Fatalf("unpaired wall effects: %v", m)
	}
}

func TestPoisonAndIceKnife(t *testing.T) {
	p := Project("5.5e", "poisons", map[string]any{"slug": "purple-worm-poison"})
	if len(p.Events) != 1 || p.Events[0].Check.GetSave().Dc.GetFixed() != 21 || p.Events[0].Effects[0].GetDamage().Amount.GetDice().Terms[0].Count != 10 {
		t.Fatalf("missing poison outcome: %v", p)
	}
	s := Project("5.5e", "spells", map[string]any{"slug": "ice-knife"})
	if len(s.Events) != 2 || s.Events[0].Check.GetAttack() == nil || s.Events[1].Check.GetSave() == nil || s.Events[1].Effects[0].GetDamage().Type != "cold" {
		t.Fatalf("missing independent damage: %v", s)
	}
}

func TestMonsterUsesLocalReferences(t *testing.T) {
	m := Project("5.5e", "monsters", map[string]any{
		"actions": []any{
			map[string]any{"id": "multi", "name": "Multiattacco", "actions": []any{
				map[string]any{"action_id": "bite", "action_name": "localized text", "count": 2.0},
				map[string]any{"spell_slug": "fireball", "action_name": "localized spell text", "count": 1.0},
			}},
			map[string]any{"id": "bite", "name": "Morso", "attack_bonus": 7.0},
		},
	})
	if m.Actions[0].Id != "multi" || len(m.Actions[0].Sequence) != 2 || m.Actions[0].Sequence[0].ActionId != "bite" || m.Actions[0].Sequence[1].Spell.GetSlug() != "fireball" {
		t.Fatalf("local action references not preserved: %v", m.Actions)
	}
}

func TestHealingWithCastingModifier(t *testing.T) {
	m := Project("5e", "spells", map[string]any{"heal_at_slot_level": map[string]any{"1": "1d8 + MOD"}})
	if len(m.Events) != 1 {
		t.Fatalf("healing events = %v", m.Events)
	}
	amount := m.Events[0].Effects[0].GetHealing().Amount
	if n, ok := amount.Number(map[string]int32{"slot_level": 1}, map[string]float64{"casting_ability_modifier": 3}); !ok || n != 7.5 {
		t.Fatalf("average = %v, %v", n, ok)
	}
}

func TestNativeCastingBelongsToOneAction(t *testing.T) {
	m := Project("5e", "monsters", map[string]any{
		"special_abilities": []any{map[string]any{"id": "casting", "spellcasting": map[string]any{"spells": []any{map[string]any{"slug": "light"}}}}},
	})
	if len(m.Grants) != 0 || len(m.Actions[0].Grants) != 1 || m.Actions[0].Grants[0].GetCast().GetSpell().GetSlug() != "light" {
		t.Fatalf("native grants = %v", m)
	}
}
