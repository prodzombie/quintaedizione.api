package mechanics

import "testing"

func TestWishStressIsCasterDamageFromLaterSpells(t *testing.T) {
	for _, ed := range []string{"5e", "5.5e"} {
		for _, locale := range []string{"en", "it"} {
			row := recordsBySlug(t, ed, locale, "Spells")["wish"]
			m := Project(ed, "spells", row)
			if row["damage"] != nil || len(m.Choices) != 1 || len(m.Choices[0].Options) < 7 {
				t.Errorf("%s %s Wish has offensive damage or lacks options", ed, locale)
			}
			found := false
			for _, event := range m.Events {
				for _, effect := range event.Effects {
					if d := effect.GetDamage(); d != nil {
						found = true
						n, ok := d.Amount.Number(map[string]int32{"subsequent_spell_level": 3}, nil)
						if event.Target != "caster" || event.When != "cast_spell_after_wish_stress_before_long_rest" || !ok || n != 16.5 {
							t.Errorf("unexpected Wish damage %v", event)
						}
					}
				}
			}
			if !found {
				t.Errorf("%s %s missing Wish stress", ed, locale)
			}
		}
	}
}

func TestSpellChecksHaveConsequences(t *testing.T) {
	for _, ed := range []string{"5e", "5.5e"} {
		for _, locale := range []string{"en", "it"} {
			for slug, row := range recordsBySlug(t, ed, locale, "Spells") {
				for _, event := range Project(ed, "spells", row).GetEvents() {
					if event.Check != nil && len(event.Effects) == 0 {
						t.Errorf("%s %s %s %s has no consequence", ed, locale, slug, event.Id)
					}
				}
			}
		}
	}
}
