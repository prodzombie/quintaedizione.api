package mechanics

import "testing"

func TestMagicItemCasting(t *testing.T) {
	for _, edition := range []string{"5e", "5.5e"} {
		t.Run(edition, func(t *testing.T) {
			staff := Project(edition, "magic-items", map[string]any{"slug": "staff-of-fire"})
			if len(staff.Grants) != 3 || len(staff.Resources) != 1 || staff.Resources[0].Capacity.GetFixed() != 10 {
				t.Fatalf("staff of fire = %v", staff)
			}
			g := staff.Grants[1]
			if g.GetCast().GetSpell().GetSlug() != "fireball" || !g.GetCast().GetSaveDc().GetCasting() || g.Activation.Costs[0].Amount.GetFixed() != 3 {
				t.Fatalf("staff fireball grant = %v", g)
			}
			lens := Project(edition, "magic-items", map[string]any{"slug": "eyes-of-charming"})
			if len(lens.Grants) != 1 || lens.Grants[0].GetCast().GetSaveDc().GetFixed() != 13 || len(lens.Resources) != 1 || lens.Resources[0].Capacity.GetFixed() != 3 {
				t.Fatalf("eyes of charming = %v", lens)
			}
			if edition == "5.5e" && len(lens.Grants[0].GetCast().SlotByCost) != 3 {
				t.Fatalf("2024 eyes of charming upcasting = %v", lens)
			}
		})
	}
}

func TestMagicItemEffects(t *testing.T) {
	for _, edition := range []string{"5e", "5.5e"} {
		t.Run(edition, func(t *testing.T) {
			wand := Project(edition, "magic-items", map[string]any{"slug": "wand-of-paralysis"})
			if len(wand.Resources) != 1 || wand.Resources[0].Capacity.GetFixed() != 7 || len(wand.Events) != 2 || wand.Events[0].Check.GetSave().GetDc().GetFixed() != 15 || wand.Events[0].Effects[0].GetCondition().GetCondition() != "paralyzed" || !wand.Events[1].Effects[0].GetCondition().GetRemove() {
				t.Fatalf("wand of paralysis = %v", wand)
			}
			staff := Project(edition, "magic-items", map[string]any{"slug": "staff-of-power"})
			if len(staff.Modifiers) != 5 {
				t.Fatalf("staff of power modifiers = %v", staff.Modifiers)
			}
		})
	}
	potion := Project("5e", "magic-items", map[string]any{"slug": "potion-of-healing-supreme"})
	if len(potion.Events) != 1 || potion.Events[0].Effects[0].GetHealing().Amount.GetDice().GetBonus() != 20 {
		t.Fatalf("supreme healing = %v", potion)
	}
	potions := Project("5.5e", "magic-items", map[string]any{"slug": "potions-of-healing"})
	if len(potions.Choices) != 1 || len(potions.Choices[0].Options) != 4 {
		t.Fatalf("2024 healing variants = %v", potions)
	}
}

func TestWeaponDamageType(t *testing.T) {
	for _, edition := range []string{"5e", "5.5e"} {
		m := Project(edition, "magic-items", map[string]any{"slug": "vicious-weapon"})
		damage := m.Events[0].Effects[0].GetDamage()
		if damage.GetType() != "" || damage.GetTypeSource() != "weapon" {
			t.Errorf("%s vicious weapon damage = %v", edition, damage)
		}
	}
}

func TestWebWandSave(t *testing.T) {
	for ed, dc := range map[string]int32{"5e": 15, "5.5e": 13} {
		m := Project(ed, "magic-items", object{"slug": "wand-of-web"})
		if got := m.Grants[0].GetCast().SaveDc.GetFixed(); got != dc {
			t.Errorf("%s Web DC %d, want %d", ed, got, dc)
		}
	}
}

func TestBootPowers(t *testing.T) {
	for _, ed := range []string{"5e", "5.5e"} {
		m := Project(ed, "magic-items", object{"slug": "boots-of-speed"})
		if len(m.Modifiers) != 2 || m.Modifiers[1].Operation != "disadvantage" || m.Modifiers[1].Target != "attacker" || m.Modifiers[1].Requirement.GetCondition() != "active" {
			t.Errorf("%s missing active opportunity attack penalty", ed)
		}
	}
	m := Project("5.5e", "magic-items", object{"slug": "winged-boots"})
	if tme := m.Duration.GetTime(); tme.GetQuantity() != 1 || tme.GetUnit() != "hour" {
		t.Error("flight must end after one hour")
	}
}
