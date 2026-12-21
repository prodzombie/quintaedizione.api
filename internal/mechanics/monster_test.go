package mechanics

import (
	"encoding/json"
	"os"
	"testing"

	v2 "github.com/prodzombie/quintaedizione.api/api/proto/catalog/v2"
)

func monsterInventory(t *testing.T, edition, locale string) []object {
	t.Helper()
	raw, err := os.ReadFile("../../data/srd/" + edition + "/" + locale + "/5e-SRD-Monsters.json")
	if err != nil {
		t.Fatal(err)
	}
	var monsters []object
	if err := json.Unmarshal(raw, &monsters); err != nil {
		t.Fatal(err)
	}
	return monsters
}

func monsterAction(m *v2.Mechanics, id string) *v2.Action {
	for _, a := range m.Actions {
		if a.Id == id {
			return a
		}
	}
	return nil
}

func TestMonsterAttackInventory(t *testing.T) {
	for _, edition := range []string{"5e", "5.5e"} {
		for _, locale := range []string{"en", "it"} {
			t.Run(edition+"/"+locale, func(t *testing.T) {
				for _, source := range monsterInventory(t, edition, locale) {
					mechanics := Project(edition, "monsters", source)
					for _, a := range objects(source["actions"]) {
						if ptr(a["attack_bonus"]) == nil {
							continue
						}
						if slug(source) == "octopus" && str(a["id"]) == "actions-2" && edition == "5e" {
							continue
						}
						act := monsterAction(mechanics, str(a["id"]))
						var attack *v2.Attack
						for _, e := range act.GetEvents() {
							if e.GetCheck().GetAttack() != nil {
								attack = e.GetCheck().GetAttack()
								break
							}
						}
						if attack == nil || attack.Type == "" || (attack.Reach == nil && attack.Range == nil) {
							t.Fatalf("%s %s lacks an attack type or distance: %v", slug(source), act.GetId(), attack)
						}
					}
				}
			})
		}
	}
}

func TestMonsterAttackExamples(t *testing.T) {
	for _, tc := range []struct {
		edition, slug, id, typ, weapon string
		reach, normal, long            float64
	}{
		{"5e", "aboleth", "actions-2", "melee", "", 10, 0, 0},
		{"5.5e", "aboleth", "actions-2", "melee", "", 15, 0, 0},
		{"5e", "goblin", "actions-2", "ranged", "shortbow", 0, 80, 320},
	} {
		for _, source := range monsterInventory(t, tc.edition, "it") {
			if slug(source) != tc.slug {
				continue
			}
			act := monsterAction(Project(tc.edition, "monsters", source), tc.id)
			a := act.GetEvents()[0].GetCheck().GetAttack()
			if a.GetType() != tc.typ || a.GetWeapon().GetSlug() != tc.weapon || a.GetReach().GetQuantity() != tc.reach || a.GetRange().GetQuantity() != tc.normal || a.GetLongRange().GetQuantity() != tc.long {
				t.Fatalf("%s %s: %v", tc.edition, tc.slug, a)
			}
		}
	}
}

func TestMonsterDamageDefenseInventory(t *testing.T) {
	simple := map[string]bool{"acid": true, "bludgeoning": true, "cold": true, "fire": true, "force": true, "lightning": true, "necrotic": true, "piercing": true, "poison": true, "psychic": true, "radiant": true, "slashing": true, "thunder": true}
	for _, edition := range []string{"5e", "5.5e"} {
		english := map[string]object{}
		for _, source := range monsterInventory(t, edition, "en") {
			english[slug(source)] = source
		}
		for _, source := range monsterInventory(t, edition, "it") {
			stats := Project(edition, "monsters", source).GetMonster()
			for _, group := range []struct {
				key    string
				actual []string
			}{{"damage_resistances", stats.Resistances}, {"damage_immunities", stats.Immunities}, {"damage_vulnerabilities", stats.Vulnerabilities}} {
				original := stringList(english[slug(source)][group.key])
				local := stringList(source[group.key])
				if len(group.actual) != len(original) || len(local) != len(original) {
					t.Fatalf("%s %s %s: mismatched defense counts", edition, slug(source), group.key)
				}
				for i, en := range original {
					want := local[i]
					if simple[en] {
						want = en
					}
					if got := group.actual[i]; got != want {
						t.Fatalf("%s %s %s = %q, want %q", edition, slug(source), group.key, got, want)
					}
				}
			}
		}
	}
}

func TestMonsterSaveAndEscapeEffects(t *testing.T) {
	for _, loc := range []string{"en", "it"} {
		for _, tc := range []struct {
			edition, slug, action, condition, outcome string
			saveDC, escapeDC                          int32
		}{
			{"5e", "adult-red-dragon", "actions-5", "frightened", "failure", 19, 0},
			{"5.5e", "aboleth", "actions-4", "charmed", "failure", 16, 0},
			{"5.5e", "aboleth", "actions-2", "grappled", "hit", 0, 14},
			{"5.5e", "constrictor-snake", "actions-2", "grappled", "failure", 12, 12},
			{"5e", "kraken", "actions-3", "grappled", "hit", 0, 18},
		} {
			for _, source := range monsterInventory(t, tc.edition, loc) {
				if slug(source) != tc.slug {
					continue
				}
				act := monsterAction(Project(tc.edition, "monsters", source), tc.action)
				var condition bool
				var saveDC, escapeDC int32
				for _, event := range act.GetEvents() {
					if save := event.GetCheck().GetSave(); save != nil {
						saveDC = save.GetDc().GetFixed()
					}
					if event.When == "escape_attempt" {
						escapeDC = event.GetCheck().GetAbility().GetDc().GetFixed()
					}
					for _, effect := range event.Effects {
						if effect.GetCondition().GetCondition() == tc.condition && effect.Outcome == tc.outcome {
							condition = true
						}
					}
				}
				if !condition || saveDC != tc.saveDC || escapeDC != tc.escapeDC {
					t.Fatalf("%s %s %s: %v", tc.edition, tc.slug, loc, act)
				}
			}
		}
	}
}

func TestMonsterLegendaryActionCosts(t *testing.T) {
	for _, edition := range []string{"5e", "5.5e"} {
		for _, loc := range []string{"en", "it"} {
			for _, source := range monsterInventory(t, edition, loc) {
				if len(objects(source["legendary_actions"])) == 0 {
					continue
				}
				mechanics := Project(edition, "monsters", source)
				resources := map[string]*v2.Resource{}
				for _, r := range mechanics.Resources {
					resources[r.Id] = r
				}
				pool := resources["legendary-actions"]
				if pool.GetCapacity().GetFixed() != 3 || len(pool.GetRecovery()) != 1 || pool.Recovery[0].When != "start_of_turn" {
					t.Fatalf("%s %s: %v", edition, slug(source), pool)
				}
				if edition == "5.5e" && slug(source) == "aboleth" {
					found := false
					for _, stat := range mechanics.Statistics {
						if stat.Statistic == "legendary_actions_in_lair" && stat.GetValue().GetFixed() == 4 {
							found = true
						}
					}
					if !found {
						t.Fatalf("missing lair capacity: %v", mechanics.Statistics)
					}
				}
				if edition == "5.5e" && slug(source) == "lich" {
					action := monsterAction(mechanics, "legendary_actions-3")
					cooldown := resources["legendary_actions-3-cooldown"]
					if cooldown.GetCapacity().GetFixed() != 1 || cooldown.GetRecovery()[0].When != "start_of_turn" || len(action.GetActivation().GetCosts()) != 2 || len(action.GetGrants()[0].GetActivation().GetCosts()) != 2 {
						t.Fatalf("lich legendary spell costs: %v", action)
					}
				}
				for _, a := range objects(source["legendary_actions"]) {
					action := monsterAction(mechanics, str(a["id"]))
					found := false
					for _, c := range action.GetActivation().GetCosts() {
						if c.Resource == pool.Id && c.GetAmount().GetFixed() > 0 {
							found = true
						}
					}
					if !found {
						t.Fatalf("%s %s %s lacks shared cost", edition, slug(source), action.Id)
					}
					if slug(source) == "aboleth" && action.Id == "legendary_actions-3" && edition == "5e" && action.Activation.Costs[0].GetAmount().GetFixed() != 2 {
						t.Fatalf("psychic drain cost: %v", action.Activation.Costs)
					}
				}
			}
		}
	}
}

func TestMonsterActionCounts(t *testing.T) {
	for _, edition := range []string{"5e", "5.5e"} {
		for _, loc := range []string{"en", "it"} {
			for _, source := range monsterInventory(t, edition, loc) {
				m := Project(edition, "monsters", source)
				for _, action := range m.Actions {
					uses := append([]*v2.ActionUse{}, action.Sequence...)
					for _, choice := range action.Choices {
						for _, option := range choice.Options {
							uses = append(uses, option.Actions...)
						}
					}
					for _, use := range uses {
						count := use.GetCountFormula()
						switch {
						case slug(source) == "hydra" && action.Id == "actions-1":
							if count.GetStatistic() != "number_of_heads" || use.Count != 0 {
								t.Fatalf("%s %s: %v", edition, loc, use)
							}
						case slug(source) == "violet-fungus" && action.Id == "actions-1" && edition == "5e":
							terms := count.GetDice().GetTerms()
							if len(terms) != 1 || terms[0].Count != 1 || terms[0].Sides != 4 || use.Count != 0 {
								t.Fatalf("%s %s: %v", edition, loc, use)
							}
						default:
							if use.Count <= 0 || count != nil {
								t.Fatalf("%s %s %s %s: %v", edition, loc, slug(source), action.Id, use)
							}
						}
					}
				}
			}
		}
	}
}

func TestMonsterBreathOptions(t *testing.T) {
	for _, loc := range []string{"en", "it"} {
		count := 0
		for _, source := range monsterInventory(t, "5e", loc) {
			m := Project("5e", "monsters", source)
			for _, raw := range objects(source["actions"]) {
				options := obj(raw["options"])
				if options == nil {
					continue
				}
				act := monsterAction(m, str(raw["id"]))
				if len(act.Choices) != 1 || act.Choices[0].Count != 1 || len(act.Choices[0].Options) != 2 || len(act.Events) != 0 {
					t.Fatalf("%s %s: %v", loc, slug(source), act)
				}
				for i, op := range objects(obj(options["from"])["options"]) {
					selection := act.Choices[0].Options[i]
					if selection.GetName() != str(op["name"]) || len(selection.GetEvents()) != 1 || len(selection.Effects) != 0 {
						t.Fatalf("%s %s option %d: %v", loc, slug(source), i, selection)
					}
					event := selection.GetEvents()[0]
					wantDC := obj(op["dc"])
					save := event.GetCheck().GetSave()
					if save.GetAbility() != refSlug(wantDC["dc_type"]) || save.GetDc().GetFixed() != integer(wantDC["dc_value"]) {
						t.Fatalf("%s %s option %d: %v", loc, slug(source), i, event)
					}
					for _, rawDamage := range objects(op["damage"]) {
						if len(event.Effects) != 1 || event.Effects[0].GetDamage().GetType() != refSlug(rawDamage["damage_type"]) || event.Effects[0].Outcome != "failure" || event.Effects[0].Success != "half" {
							t.Fatalf("%s %s option %d: %v", loc, slug(source), i, event)
						}
					}
				}
				count++
			}
		}
		if count != 20 {
			t.Fatalf("%s: %d breath choices, want 20", loc, count)
		}
	}
}

func TestMonsterNonDamagingBreathEffects(t *testing.T) {
	for _, loc := range []string{"en", "it"} {
		for _, source := range monsterInventory(t, "5e", loc) {
			for _, raw := range objects(source["actions"]) {
				if obj(raw["options"]) == nil {
					continue
				}
				action := monsterAction(Project("5e", "monsters", source), str(raw["id"]))
				option := action.Choices[0].Options[1]
				effects := option.Events[0].Effects
				if len(effects) == 0 {
					t.Fatalf("%s %s: missing breath effect", loc, slug(source))
				}
				for _, effect := range effects {
					if effect.Outcome != "failure" || effect.GetDamage() != nil {
						t.Fatalf("%s %s: %v", loc, slug(source), effect)
					}
				}
				switch slug(source) {
				case "brass-dragon-wyrmling", "young-brass-dragon", "adult-brass-dragon", "ancient-brass-dragon":
					minutes := map[string]float64{"brass-dragon-wyrmling": 1, "young-brass-dragon": 5, "adult-brass-dragon": 10, "ancient-brass-dragon": 10}
					if effects[0].GetCondition().GetCondition() != "unconscious" || effects[0].GetDuration().GetTime().GetQuantity() != minutes[slug(source)] {
						t.Fatalf("%s %s: %v", loc, slug(source), effects)
					}
				case "bronze-dragon-wyrmling", "young-bronze-dragon", "adult-bronze-dragon", "ancient-bronze-dragon":
					feet := map[string]float64{"bronze-dragon-wyrmling": 30, "young-bronze-dragon": 40, "adult-bronze-dragon": 60, "ancient-bronze-dragon": 60}
					move := effects[0].GetMovement()
					if move.GetMode() != "push_away" || move.GetDistance().GetMeasure().GetQuantity() != feet[slug(source)] || move.GetDistance().GetMeasure().GetUnit() != "ft" {
						t.Fatalf("%s %s: %v", loc, slug(source), effects)
					}
				case "copper-dragon-wyrmling", "young-copper-dragon", "adult-copper-dragon", "ancient-copper-dragon":
					if len(effects) != 4 || effects[0].GetModifier().GetStatistic() != "speed.all" || effects[0].GetModifier().GetValue().GetMeasure().GetQuantity() != 0.5 {
						t.Fatalf("%s %s: %v", loc, slug(source), effects)
					}
				case "gold-dragon-wyrmling", "young-gold-dragon", "adult-gold-dragon", "ancient-gold-dragon":
					if len(effects) != 3 || effects[0].GetModifier().GetOperation() != "disadvantage" {
						t.Fatalf("%s %s: %v", loc, slug(source), effects)
					}
				case "silver-dragon-wyrmling", "young-silver-dragon", "adult-silver-dragon", "ancient-silver-dragon":
					if effects[0].GetCondition().GetCondition() != "paralyzed" || effects[0].GetDuration().GetTime().GetQuantity() != 1 {
						t.Fatalf("%s %s: %v", loc, slug(source), effects)
					}
				}
			}
		}
	}
}
