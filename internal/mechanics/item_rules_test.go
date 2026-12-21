package mechanics

import (
	"fmt"
	"testing"
)

func TestBottleOutcomesByEdition(t *testing.T) {
	for _, tc := range []struct {
		edition       string
		sides, wishes int32
	}{{"5e", 100, 3}, {"5.5e", 10, 1}} {
		m := Project(tc.edition, "magic-items", map[string]any{"slug": "efreeti-bottle"})
		ch := m.Actions[0].Choices[0]
		if ch.Timing != "random" || ch.Roll.Terms[0].Sides != tc.sides || len(ch.Options) != 3 {
			t.Fatalf("%s first opening = %v", tc.edition, ch)
		}
		wish := ch.Options[2]
		if wish.Results[len(wish.Results)-1] != tc.sides || wish.Effects[0].GetRule().References[0].Slug != "efreeti" {
			t.Fatalf("%s wish = %v", tc.edition, wish)
		}
		var count int32
		for _, p := range wish.Effects[0].GetRule().Parameters {
			if p.Statistic == "wishes" {
				count = p.Value.GetFixed()
			}
		}
		if count != tc.wishes {
			t.Errorf("%s wishes = %d, want %d", tc.edition, count, tc.wishes)
		}
	}
}

func TestDeckOfIllusionsDraws(t *testing.T) {
	for _, edition := range []string{"5e", "5.5e"} {
		action := Project(edition, "magic-items", map[string]any{"slug": "deck-of-illusions"}).Actions[0]
		if len(action.Choices) != 1 {
			t.Fatalf("%s draw = %v", edition, action)
		}
		draw := action.Choices[0]
		if draw.Timing != "random" || len(draw.Options) != 33 {
			t.Fatalf("%s draw = %v", edition, draw)
		}
		if edition == "5e" {
			if draw.Roll != nil || draw.Options[0].Id != "ace_of_hearts" || draw.Options[0].Effects[0].GetRule().Subject != "red_dragon" {
				t.Errorf("card draw = %v", draw.Options[0])
			}
			continue
		}
		var result int32
		for _, option := range draw.Options {
			for _, n := range option.Results {
				result++
				if n != result {
					t.Fatalf("%s has roll %d, want %d", option.Id, n, result)
				}
			}
		}
		if result != 100 || draw.Options[0].Effects[0].GetRule().References[0].Slug != "adult-red-dragon" {
			t.Errorf("percentile draw = %v", draw)
		}
	}
}

func TestItemPowers(t *testing.T) {
	for _, edition := range []string{"5e", "5.5e"} {
		staff := Project(edition, "magic-items", map[string]any{"slug": "staff-of-thunder-and-lightning"})
		if len(staff.Actions) != 5 || len(staff.Events) != 0 {
			t.Fatalf("%s staff has %d actions and %d standalone events", edition, len(staff.Actions), len(staff.Events))
		}
		combined := staff.Actions[4]
		first, second := "lightning-strike", "thunderclap"
		if edition == "5.5e" {
			first, second = "lightning", "thunder"
		}
		if len(combined.Activation.Costs) != 1 || combined.Activation.Costs[0].Resource != "thunder-and-lightning" || len(combined.Events) != 2 || combined.Events[0].Id != first || combined.Events[1].Id != second {
			t.Errorf("%s combined power = %v", edition, combined)
		}
		striking := Project(edition, "magic-items", map[string]any{"slug": "staff-of-striking"})
		if len(striking.Actions) != 3 {
			t.Fatalf("%s strikes = %v", edition, striking.Actions)
		}
		for i, a := range striking.Actions {
			charges := int32(i + 1)
			if a.Activation.Costs[0].Amount.GetFixed() != charges || a.Events[0].Effects[0].GetDamage().Amount.GetDice().Terms[0].Count != charges {
				t.Errorf("%s %d-charge strike = %v", edition, charges, a)
			}
		}
	}
}

func TestDustOfDryness(t *testing.T) {
	for _, edition := range []string{"5e", "5.5e"} {
		dust := Project(edition, "magic-items", map[string]any{"slug": "dust-of-dryness"})
		costs := dust.Actions[0].Activation.Costs
		if len(costs) != 1 || costs[0].Resource != "pinches" || costs[0].Amount.GetFixed() != 1 {
			t.Errorf("%s costs = %v", edition, costs)
		}
		save := dust.Actions[0].Choices[0].Options[1].Events[0]
		if save.Check.GetSave().Ability != "con" || save.Check.GetSave().Dc.GetFixed() != 13 || save.Effects[0].Outcome != "failure" || save.Effects[0].Success != "half" {
			t.Errorf("%s water elemental save = %v", edition, save)
		}
	}
}

func TestIounStoneBenefits(t *testing.T) {
	abilities := map[string]string{"agility": "dexterity", "fortitude": "constitution", "insight": "wisdom", "intellect": "intelligence", "leadership": "charisma", "strength": "strength"}
	for _, tc := range []struct {
		edition             string
		absorption, reserve int32
	}{{"5e", 50, 3}, {"5.5e", 20, 4}} {
		options := Project(tc.edition, "magic-items", map[string]any{"slug": "ioun-stone"}).Actions[0].Choices[0].Options
		if len(options) != 14 {
			t.Errorf("%s has %d stones", tc.edition, len(options))
		}
		for _, option := range options {
			if ability, ok := abilities[option.Id]; ok {
				mod := option.Effects[0].GetModifier()
				if mod.GetStatistic() != ability || mod.Operation != "add" || mod.Value.GetFixed() != 2 {
					t.Errorf("%s %s benefit = %v", tc.edition, option.Id, option.Effects)
				}
				if tc.edition == "5e" {
					variant := Project(tc.edition, "magic-items", map[string]any{"slug": "ioun-stone-of-" + option.Id})
					if len(variant.Modifiers) != 1 || variant.Modifiers[0].Statistic != ability || variant.Modifiers[0].Requirement.GetCondition() != "maximum_score_20" {
						t.Errorf("%s variant = %v", option.Id, variant)
					}
				}
			}
			switch option.Id {
			case "greater_absorption":
				if option.Effects[0].GetRule().Parameters[1].Value.GetFixed() != tc.absorption {
					t.Errorf("%s absorption = %v", tc.edition, option)
				}
			case "reserve":
				if option.Effects[0].GetRule().Parameters[0].Value.GetFixed() != tc.reserve {
					t.Errorf("%s reserve = %v", tc.edition, option)
				}
			case "protection":
				if option.Effects[0].GetModifier().GetStatistic() != "armor_class" {
					t.Errorf("protection = %v", option)
				}
			case "regeneration":
				if option.Events[0].When != "end_of_each_hour" || option.Events[0].Effects[0].GetHealing().Amount.GetFixed() != 15 {
					t.Errorf("regeneration = %v", option)
				}
			}
		}
	}
}

func TestApparatusLevers(t *testing.T) {
	for _, edition := range []string{"5e", "5.5e"} {
		m := Project(edition, "magic-items", map[string]any{"slug": "apparatus-of-the-crab"})
		choices := m.Actions[0].Choices
		if len(choices) != 1 || choices[0].Count != 2 || !choices[0].UpTo || len(choices[0].Options) != 20 {
			t.Errorf("%s levers = %v", edition, choices)
			continue
		}
		for i, option := range choices[0].Options {
			want := fmt.Sprintf("lever_%d_%s", i/2+1, []string{"up", "down"}[i%2])
			if option.Id != want || len(option.Effects)+len(option.Events) == 0 {
				t.Errorf("%s %s = %v", edition, want, option)
			}
		}
		claws := choices[0].Options[8:10]
		for _, claw := range claws {
			attack := claw.Events[0].Check.GetAttack()
			if attack.GetBonus() != 8 || attack.Reach.Quantity != 5 {
				t.Errorf("claw attack = %v", attack)
			}
		}
		damage := claws[0].Events[0].Effects[0].GetDamage()
		dice := damage.Amount.GetDice().Terms[0]
		grapple := claws[1].Events[0].Effects
		if damage.Type != "bludgeoning" || dice.Count != 2 || dice.Sides != 6 || grapple[0].GetCondition().Condition != "grappled" || grapple[1].GetRule().Parameters[0].Value.GetFixed() != 15 {
			t.Errorf("%s claws = %v", edition, claws)
		}
	}
}

func TestExtradimensionalGates(t *testing.T) {
	for _, edition := range []string{"5e", "5.5e"} {
		for _, slug := range []string{"bag-of-holding", "handy-haversack", "portable-hole", "mirror-of-life-trapping"} {
			m := Project(edition, "magic-items", map[string]any{"slug": slug})
			found := false
			for _, event := range m.Events {
				if event.When != "placed_in_extradimensional_space" {
					continue
				}
				found = true
				destroy, transport := event.Effects[0].GetRule(), event.Effects[1].GetRule()
				if destroy.Subject != "both_items" || transport.Subject != "astral_plane" || transport.Parameters[0].Value.GetFixed() != 10 {
					t.Errorf("%s %s gate = %v", edition, slug, event)
				}
				cover := edition == "5.5e" && slug != "bag-of-holding"
				if (event.Target == "creatures_without_total_cover") != cover {
					t.Errorf("%s %s target = %v", edition, slug, event.Target)
				}
			}
			if found != (edition == "5.5e" || slug != "mirror-of-life-trapping") {
				t.Errorf("%s %s gate present = %t", edition, slug, found)
			}
		}
	}
}

func TestSlayerWeapons(t *testing.T) {
	for _, edition := range []string{"5e", "5.5e"} {
		for creature, count := range map[string]int32{"dragon": 3, "giant": 2} {
			m := Project(edition, "magic-items", map[string]any{"slug": creature + "-slayer"})
			if len(m.Events) == 0 {
				t.Errorf("%s %s slayer missing hit", edition, creature)
				continue
			}
			hit := m.Events[0]
			damage := hit.Effects[0].GetDamage()
			if hit.When != "weapon_hit" || hit.Target != "target_"+creature || hit.Check != nil || damage.GetTypeSource() != "weapon" || damage.Amount.GetDice().Terms[0].Count != count || damage.Amount.GetDice().Terms[0].Sides != 6 {
				t.Errorf("%s %s hit = %v", edition, creature, hit)
			}
			if creature == "giant" {
				if len(m.Events) != 2 {
					t.Fatalf("%s knockdown missing", edition)
				}
				knockdown := m.Events[1]
				save := knockdown.Check.GetSave()
				if knockdown.When != hit.When || knockdown.Target != hit.Target || save.GetAbility() != "str" || save.GetDc().GetFixed() != 15 || knockdown.Effects[0].Outcome != "failure" || knockdown.Effects[0].GetCondition().GetCondition() != "prone" {
					t.Errorf("%s knockdown = %v", edition, knockdown)
				}
			}
		}
	}
}

func TestDwarvenThrowerDamage(t *testing.T) {
	for _, edition := range []string{"5e", "5.5e"} {
		m := Project(edition, "magic-items", map[string]any{"slug": "dwarven-thrower"})
		if len(m.Events) != 2 {
			t.Errorf("%s ranged hits = %v", edition, m.Events)
			continue
		}
		for i, target := range []string{"target_non_giant", "target_giant"} {
			hit := m.Events[i]
			damage := hit.Effects[0].GetDamage()
			term := damage.Amount.GetDice().Terms[0]
			if hit.When != "ranged_hit" || hit.Target != target || term.Count != int32(i+1) || term.Sides != 8 {
				t.Errorf("%s hit = %v", edition, hit)
			}
			if edition == "5e" && damage.TypeSource != "weapon" || edition == "5.5e" && damage.Type != "force" {
				t.Errorf("%s damage = %v", edition, damage)
			}
		}
	}
}

func TestDefensiveItemReactions(t *testing.T) {
	for _, edition := range []string{"5e", "5.5e"} {
		for _, tc := range []struct {
			slug, trigger, kind, stat string
			feet                      int32
		}{
			{"dwarven-plate", "forced_movement_along_ground", "reduce", "max_reduction_ft", 10},
			{"arrow-catching-shield", "ranged_attack_against_nearby_target", "redirect", "target_within_ft", 5},
		} {
			m := Project(edition, "magic-items", map[string]any{"slug": tc.slug})
			if len(m.Actions) != 1 {
				t.Errorf("%s %s reactions = %v", edition, tc.slug, m.Actions)
				continue
			}
			a := m.Actions[0]
			rule := a.Events[0].Effects[0].GetRule()
			if a.Activation.Economy != "reaction" || a.Activation.Trigger != tc.trigger || a.Events[0].Target != "self" || rule.Kind != tc.kind || rule.Parameters[0].Statistic != tc.stat || rule.Parameters[0].Value.GetFixed() != tc.feet {
				t.Errorf("%s %s reaction = %v", edition, tc.slug, a)
			}
		}
	}
}

func TestScimitarOfSpeedBonusAttack(t *testing.T) {
	for _, edition := range []string{"5e", "5.5e"} {
		m := Project(edition, "magic-items", map[string]any{"slug": "scimitar-of-speed"})
		if len(m.Actions) != 1 {
			t.Errorf("%s actions = %v", edition, m.Actions)
			continue
		}
		a := m.Actions[0]
		rule := a.Events[0].Effects[0].GetRule()
		if a.Activation.Economy != "bonus_action" || a.Activation.Trigger != "own_turn" || rule.Kind != "attack" || rule.Subject != "weapon" || rule.Parameters[0].Statistic != "attacks" || rule.Parameters[0].Value.GetFixed() != 1 {
			t.Errorf("%s attack = %v", edition, a)
		}
	}
}

func TestManualOfGolemsUnqualifiedReader(t *testing.T) {
	for _, edition := range []string{"5e", "5.5e"} {
		slugs := []string{"manual-of-golems"}
		if edition == "5e" {
			for _, kind := range []string{"clay", "flesh", "iron", "stone"} {
				slugs = append(slugs, "manual-of-golems-"+kind)
			}
		}
		for _, slug := range slugs {
			m := Project(edition, "magic-items", map[string]any{"slug": slug})
			found := false
			for _, event := range m.Events {
				if event.When != "attempt_to_read_without_qualification" {
					continue
				}
				term := event.Effects[0].GetDamage().Amount.GetDice().Terms[0]
				found = event.Target == "reader" && event.Effects[0].GetDamage().Type == "psychic" && term.Count == 6 && term.Sides == 6
			}
			if !found {
				t.Errorf("%s %s lacks reader damage", edition, slug)
			}
		}
	}
}
