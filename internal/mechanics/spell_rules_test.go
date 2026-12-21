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

func TestSpellOptionsHaveDistinctIDs(t *testing.T) {
	for _, ed := range []string{"5e", "5.5e"} {
		for slug, row := range recordsBySlug(t, ed, "en", "Spells") {
			for _, choice := range Project(ed, "spells", row).Choices {
				seen := map[string]bool{}
				for _, option := range choice.Options {
					if option.Id != "" && seen[option.Id] {
						t.Errorf("%s %s %s repeats option %q", ed, slug, choice.Id, option.Id)
					}
					seen[option.Id] = true
				}
			}
		}
	}
}

func TestArcaneHandCrush(t *testing.T) {
	for ed, base := range map[string]int32{"5e": 2, "5.5e": 4} {
		for _, locale := range []string{"en", "it"} {
			m := Project(ed, "spells", recordsBySlug(t, ed, locale, "Spells")["arcane-hand"])
			found := false
			for _, event := range m.Events {
				if event.Id != "crush" {
					continue
				}
				found = true
				damage := event.Effects[0].GetDamage()
				if event.When != "bonus_action" || event.Target != "creature_grappled_by_hand" || damage.GetType() != "bludgeoning" {
					t.Errorf("%s %s crush %v", ed, locale, event)
				}
				for slot := int32(5); slot <= 9; slot++ {
					n, ok := damage.GetAmount().Number(map[string]int32{"slot_level": slot}, map[string]float64{"casting_ability_modifier": 3})
					if !ok || n != float64(base+2*(slot-5))*3.5+3 {
						t.Errorf("%s %s slot %d crush damage %v", ed, locale, slot, n)
					}
				}
			}
			if !found {
				t.Errorf("%s %s missing crush", ed, locale)
			}
		}
	}
}

func TestSpellTargetLimits(t *testing.T) {
	for _, ed := range []string{"5e", "5.5e"} {
		spells := []string{"animal-friendship", "bane", "banishment", "bless", "blindness-deafness", "charm-person", "enhance-ability", "fly", "heroism", "hold-monster", "hold-person", "invisibility", "longstrider"}
		if ed == "5.5e" {
			spells = append(spells, "charm-monster", "freedom-of-movement", "gaseous-form", "hideous-laughter", "jump", "spider-climb")
		}
		for _, locale := range []string{"en", "it"} {
			rows := recordsBySlug(t, ed, locale, "Spells")
			for _, slug := range spells {
				m := Project(ed, "spells", rows[slug])
				base := int32(1)
				if slug == "bane" || slug == "bless" {
					base = 3
				}
				found := false
				for _, stat := range m.Statistics {
					if stat.Statistic != "targets" {
						continue
					}
					found = true
					for slot := m.GetLevel(); slot <= 9; slot++ {
						n, ok := stat.Value.Number(map[string]int32{"slot_level": slot}, nil)
						if !ok || n != float64(base+slot-m.GetLevel()) {
							t.Errorf("%s %s %s slot %d targets %v", ed, locale, slug, slot, n)
						}
					}
				}
				if !found {
					t.Errorf("%s %s %s missing target limit", ed, locale, slug)
				}
			}
		}
	}
}

func TestMeldIntoStoneExpulsion(t *testing.T) {
	for ed, kind := range map[string]string{"5e": "bludgeoning", "5.5e": "force"} {
		for _, locale := range []string{"en", "it"} {
			m := Project(ed, "spells", recordsBySlug(t, ed, locale, "Spells")["meld-into-stone"])
			want := map[string]float64{"stone_partially_destroyed_or_no_longer_fits": 21, "stone_destroyed_or_transmuted": 50}
			for _, event := range m.Events {
				if event.Id == "cast" && len(event.Effects) == 1 && event.Effects[0].GetRule().GetSubject() == "stone" {
					continue
				}
				n, ok := event.Effects[0].GetDamage().GetAmount().Number(map[string]int32{"slot_level": 9}, nil)
				if !ok || n != want[event.When] || event.Target != "caster" || event.Effects[0].GetDamage().GetType() != kind || len(event.Effects) != 2 || event.Effects[1].GetCondition().GetCondition() != "prone" {
					t.Errorf("%s %s unexpected event %v", ed, locale, event)
				}
				delete(want, event.When)
			}
			if len(want) != 0 {
				t.Errorf("%s %s missing expulsion %v", ed, locale, want)
			}
		}
	}
}

func TestEldritchBlastBeams(t *testing.T) {
	for _, ed := range []string{"5e", "5.5e"} {
		for _, locale := range []string{"en", "it"} {
			m := Project(ed, "spells", recordsBySlug(t, ed, locale, "Spells")["eldritch-blast"])
			if len(m.Statistics) != 1 || m.Statistics[0].Statistic != "beams" || len(m.Events) != 1 || m.Events[0].When != "each_beam" || m.Events[0].GetCheck().GetAttack().GetType() != "ranged" {
				t.Errorf("%s %s expected separate attack per beam", ed, locale)
				continue
			}
			for level, want := range map[int32]float64{1: 1, 4: 1, 5: 2, 10: 2, 11: 3, 16: 3, 17: 4, 20: 4} {
				axes := map[string]int32{"character_level": level}
				n, ok := m.Statistics[0].Value.Number(axes, nil)
				hit := m.Events[0].Effects[0]
				damage, valid := hit.GetDamage().GetAmount().Number(axes, nil)
				if !ok || n != want || !valid || damage != 5.5 || hit.Outcome != "hit" || hit.GetDamage().GetType() != "force" {
					t.Errorf("%s %s level %d beams %v damage %v", ed, locale, level, n, damage)
				}
			}
		}
	}
}
