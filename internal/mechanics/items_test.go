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
