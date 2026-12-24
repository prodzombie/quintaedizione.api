package mechanics

import "testing"

func TestVeteranMakesOnlyOneShortswordAttack(t *testing.T) {
	for _, loc := range []string{"en", "it"} {
		monsters := recordsBySlug(t, "5e", loc, "Monsters")
		for _, name := range []string{"veteran", "half-red-dragon-veteran"} {
			m := Project("5e", "monsters", monsters[name])
			seq := monsterAction(m, "actions-1").GetSequence()
			if len(seq) != 2 || seq[0].ActionId != "actions-2" || seq[0].Count != 2 || seq[1].ActionId != "actions-3" || seq[1].Count != 1 {
				t.Errorf("%s %s: %v", loc, name, seq)
			}
		}
	}
}

func TestDryadAddsCharmToEitherAttack(t *testing.T) {
	for _, loc := range []string{"en", "it"} {
		m := Project("5.5e", "monsters", recordsBySlug(t, "5.5e", loc, "Monsters")["dryad"])
		choices := monsterAction(m, "actions-1").GetChoices()
		if len(choices) != 1 || choices[0].Count != 1 || len(choices[0].Options) != 4 {
			t.Fatalf("%s: %v", loc, choices)
		}
		seen := map[string]bool{}
		for _, option := range choices[0].Options {
			steps := option.Actions
			if len(steps) < 1 || len(steps) > 2 || steps[0].Count != 1 || (steps[0].ActionId != "actions-2" && steps[0].ActionId != "actions-3") {
				t.Fatalf("%s: expected one attack, got %v", loc, steps)
			}
			key := steps[0].ActionId
			if len(steps) == 2 {
				if steps[1].Count != 1 || steps[1].Spell.GetSlug() != "charm-monster" {
					t.Fatalf("%s: expected charm after attack, got %v", loc, steps)
				}
				key += "+charm"
			}
			if seen[key] {
				t.Errorf("%s: duplicate alternative %s", loc, key)
			}
			seen[key] = true
		}
	}
}
