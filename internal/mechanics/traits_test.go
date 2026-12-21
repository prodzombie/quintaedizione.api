package mechanics

import "testing"

func TestDraconicBreathWeapons(t *testing.T) {
	for _, language := range []string{"en", "it"} {
		count := 0
		for _, record := range catalogRecords(t, "5e", language, "Traits") {
			specific := obj(record["trait_specific"])
			breath := obj(specific["breath_weapon"])
			if breath == nil {
				continue
			}
			count++
			m := Project("5e", "traits", record)
			if len(m.Actions) != 1 || len(m.Areas) != 1 || len(m.Resources) != 1 || len(m.Modifiers) != 1 {
				t.Fatalf("%s %s: missing breath weapon mechanics: %v", language, slug(record), m)
			}
			a := m.Actions[0]
			r := m.Resources[0]
			if a.Name != str(breath["name"]) || a.Activation.GetEconomy() != "action" || len(a.Activation.GetCosts()) != 1 || a.Activation.Costs[0].Resource != r.Id || a.Activation.Costs[0].Amount.GetFixed() != 1 {
				t.Fatalf("%s %s: invalid activation: %v", language, slug(record), a)
			}
			if r.Capacity.GetFixed() != integer(obj(breath["usage"])["times"]) || len(r.Recovery) != 2 || r.Recovery[0].When != "short_rest" || r.Recovery[1].When != "long_rest" {
				t.Fatalf("%s %s: invalid breath resource: %v", language, slug(record), r)
			}
			area := m.Areas[0]
			sourceArea := obj(breath["area_of_effect"])
			if area.Shape != str(sourceArea["type"]) || area.Size.GetQuantity() != float64(integer(sourceArea["size"])) || area.Size.GetUnit() != "ft" {
				t.Fatalf("%s %s: invalid area: %v", language, slug(record), area)
			}
			if len(a.Events) != 1 || a.Events[0].Area != area.Id || a.Events[0].Check.GetSave().GetAbility() != refSlug(obj(breath["dc"])["dc_type"]) || len(a.Events[0].Effects) != 1 {
				t.Fatalf("%s %s: invalid breath event: %v", language, slug(record), a.Events)
			}
			e := a.Events[0].Effects[0]
			d := e.GetDamage()
			typ := refSlug(specific["damage_type"])
			p := d.GetAmount().GetProgression()
			if d.GetType() != typ || e.Outcome != "failure" || e.Success != "half" || p.GetAxis() != "character_level" || p.GetExact() || len(p.GetThresholds()) != 4 {
				t.Fatalf("%s %s: invalid damage: %v", language, slug(record), e)
			}
			for i, level := range []int32{1, 6, 11, 16} {
				threshold := p.Thresholds[i]
				terms := threshold.Value.GetDice().GetTerms()
				if threshold.Level != level || len(terms) != 1 || terms[0].Count != int32(i+2) || terms[0].Sides != 6 {
					t.Fatalf("%s %s: invalid breath progression: %v", language, slug(record), p)
				}
			}
			mod := m.Modifiers[0]
			if mod.Statistic != "damage_resistance."+typ || mod.Operation != "grant" || !mod.Value.GetFlag() {
				t.Fatalf("%s %s: invalid resistance: %v", language, slug(record), mod)
			}
			if !m.Partial || !a.Partial || a.Events[0].Check.GetSave().Dc != nil {
				t.Fatalf("%s %s: dynamic save DC must remain partial: %v", language, slug(record), m)
			}
		}
		if count != 10 {
			t.Fatalf("%s breath weapons checked = %d", language, count)
		}
	}
}
