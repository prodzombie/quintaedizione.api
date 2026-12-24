package mechanics

import (
	"strings"
	"testing"

	v2 "github.com/prodzombie/quintaedizione.api/api/proto/catalog/v2"
	"google.golang.org/protobuf/proto"
)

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

func TestOptionalAndConditionalMonsterActions(t *testing.T) {
	for _, loc := range []string{"en", "it"} {
		old := recordsBySlug(t, "5e", loc, "Monsters")
		modern := recordsBySlug(t, "5.5e", loc, "Monsters")
		multi := func(edition, slug string) *v2.Action {
			records := old
			if edition == "5.5e" {
				records = modern
			}
			return monsterAction(Project(edition, "monsters", records[slug]), "actions-1")
		}
		for _, name := range []string{"veteran", "half-red-dragon-veteran"} {
			seq := multi("5e", name).Sequence
			if seq[0].Optional || !seq[1].Optional || seq[1].Requirement.GetCondition() != "weapon_drawn.shortsword" {
				t.Errorf("%s %s: %v", loc, name, seq)
			}
		}
		dragons := 0
		for name := range old {
			if !(strings.HasPrefix(name, "adult-") || strings.HasPrefix(name, "ancient-")) || !strings.HasSuffix(name, "-dragon") {
				continue
			}
			seq := multi("5e", name).Sequence
			if len(seq) != 3 || !seq[0].Optional || seq[0].ActionId != "actions-5" || seq[1].Optional || seq[1].Count != 1 || seq[2].Optional || seq[2].Count != 2 {
				t.Errorf("%s %s: %v", loc, name, seq)
			}
			dragons++
		}
		if dragons != 20 {
			t.Errorf("%s: %d dragons", loc, dragons)
		}
		for _, option := range multi("5e", "tarrasque").Choices[0].Options {
			if !option.Actions[0].Optional || option.Actions[0].ActionId != "actions-6" {
				t.Errorf("%s: %v", loc, option)
			}
		}
		golem := multi("5.5e", "clay-golem").Choices[0].Options
		haste := golem[1].Requirement.GetAction()
		if golem[0].Requirement != nil || golem[0].Actions[0].Count != 2 || golem[1].Actions[0].Count != 3 || haste.GetActionId() != "bonus_actions-1" || haste.GetState() != "used_this_turn" {
			t.Errorf("%s: %v", loc, golem)
		}
		grick := multi("5e", "grick").Sequence[1]
		hit := grick.Requirement.GetAction()
		if !grick.Optional || hit.GetActionId() != "actions-2" || hit.GetState() != "hit_in_sequence" || !hit.SameTarget || hit.Count != 1 {
			t.Errorf("%s: %v", loc, grick)
		}
		for _, name := range []string{"gibbering-mouther", "nalfeshnee", "doppelganger"} {
			edition := "5e"
			if name == "doppelganger" {
				edition = "5.5e"
			}
			matched := 0
			for _, step := range multi(edition, name).Sequence {
				if r := step.Requirement.GetAction(); r.GetState() == "available" && r.ActionId == step.ActionId && !step.Optional {
					matched++
				}
			}
			if matched != 1 {
				t.Errorf("%s %s: expected one use conditional on availability", loc, name)
			}
		}
		aboleth := multi("5.5e", "aboleth").Choices[0]
		anyAvailable := aboleth.Requirement.GetAny().GetRequirements()
		if len(anyAvailable) != 2 {
			t.Fatalf("%s: %v", loc, aboleth)
		}
		for i, r := range anyAvailable {
			if r.GetAction().GetActionId() != aboleth.Options[i].Actions[0].ActionId || r.GetAction().GetState() != "available" {
				t.Errorf("%s: %v", loc, r)
			}
		}
	}
}

func TestMultiattackFactsResolveInBothLanguages(t *testing.T) {
	for edition, facts := range multiattacks {
		en := recordsBySlug(t, edition, "en", "Monsters")
		it := recordsBySlug(t, edition, "it", "Monsters")
		for slug, rules := range facts {
			for id, fact := range rules {
				m := Project(edition, "monsters", en[slug])
				action := monsterAction(m, id)
				translated := monsterAction(Project(edition, "monsters", it[slug]), id)
				if action == nil || translated == nil {
					t.Fatalf("%s %s %s: missing action", edition, slug, id)
				}
				refs := map[string]*v2.ActionUse{}
				for _, a := range []*v2.Action{action, translated} {
					steps := append([]*v2.ActionUse{}, a.Sequence...)
					for _, choice := range a.Choices {
						for i, op := range choice.Options {
							steps = append(steps, op.Actions...)
							if !proto.Equal(op.Requirement, fact.Options[i].rule) {
								t.Fatalf("%s: wrong prerequisite %d", slug, i)
							}
						}
						if !proto.Equal(choice.Requirement, fact.Choice.rule) {
							t.Fatalf("%s: lost choice prerequisite", slug)
						}
					}
					for _, step := range steps {
						refs[step.ActionId] = step
						step.Note = ""
					}
				}
				for _, ref := range fact.Optional {
					if !refs[ref].GetOptional() {
						t.Errorf("%s: optional action %s missing", slug, ref)
					}
				}
				for ref, req := range fact.Requires {
					if !proto.Equal(refs[ref].GetRequirement(), req.rule) {
						t.Errorf("%s: conditional action %s missing", slug, ref)
					}
				}
				for idx := range fact.Options {
					if len(action.Choices) != 1 || idx >= len(action.Choices[0].Options) {
						t.Errorf("%s: missing alternative %d", slug, idx)
					}
				}
				action.Name, translated.Name = "", ""
				if !proto.Equal(action, translated) {
					t.Errorf("%s: mismatched rules %v / %v", slug, action, translated)
				}
			}
		}
	}
}
