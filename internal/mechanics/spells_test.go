package mechanics

import (
	"encoding/json"
	"os"
	"testing"

	v2 "github.com/prodzombie/quintaedizione.api/api/proto/catalog/v2"
	"google.golang.org/protobuf/proto"
)

func spellCatalog(t *testing.T, edition, locale string) map[string]object {
	t.Helper()
	data, err := os.ReadFile("../../data/srd/" + edition + "/" + locale + "/5e-SRD-Spells.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows []object
	if err := json.Unmarshal(data, &rows); err != nil {
		t.Fatal(err)
	}
	catalog := make(map[string]object, len(rows))
	for _, row := range rows {
		catalog[slug(row)] = row
	}
	return catalog
}

func TestSpellSemanticOutcomes(t *testing.T) {
	for _, edition := range []string{"5e", "5.5e"} {
		t.Run(edition, func(t *testing.T) {
			for _, locale := range []string{"en", "it"} {
				t.Run(locale, func(t *testing.T) {
					catalog := spellCatalog(t, edition, locale)
					spell := func(name string) *v2.Mechanics {
						t.Helper()
						row := catalog[name]
						if row == nil {
							t.Fatalf("missing spell %s", name)
						}
						return Project(edition, "spells", row)
					}
					hold := spell("hold-person").GetEvents()
					if len(hold) != 2 || hold[0].GetCheck().GetSave().GetAbility() != "wis" || hold[0].GetEffects()[0].GetCondition().GetCondition() != "paralyzed" || hold[1].GetWhen() != "end_target_turn" || !hold[1].GetEffects()[0].GetCondition().GetRemove() {
						t.Errorf("hold person = %v", hold)
					}
					gain := spell("false-life").GetEvents()[0].GetEffects()[0].GetHealing()
					want := 16.5
					if edition == "5.5e" {
						want = 19
					}
					if n, ok := gain.GetAmount().Number(map[string]int32{"slot_level": 3}, nil); !gain.GetTemporary() || !ok || n != want {
						t.Errorf("false life = %v, %v, %v", gain, n, ok)
					}
					bark := spell("barkskin").GetModifiers()
					minimum := float64(16)
					if edition == "5.5e" {
						minimum = 17
					}
					if len(bark) != 1 {
						t.Errorf("barkskin = %v", bark)
					} else if n, ok := bark[0].ApplyNumeric(12, nil, nil); !ok || n != minimum {
						t.Errorf("barkskin AC = %v, %v", n, ok)
					}
					step := spell("misty-step").GetEvents()
					if len(step) != 1 || step[0].GetEffects()[0].GetMovement().GetMode() != "teleport" || step[0].GetEffects()[0].GetMovement().GetDistance().GetMeasure().GetQuantity() != 30 {
						t.Errorf("misty step = %v", step)
					}
					acid := spell("acid-arrow").GetEvents()
					if len(acid) != 2 || acid[0].GetEffects()[0].GetSuccess() != "half" || acid[1].GetWhen() != "end_next_target_turn" || acid[1].GetEffects()[0].GetDamage().GetAmount().GetProgression().GetThresholds()[0].GetValue().GetDice().GetTerms()[0].GetCount() != 2 {
						t.Errorf("acid arrow = %v", acid)
					}
				})
			}
		})
	}
}

func TestSpellSupplementsAreLocaleIndependent(t *testing.T) {
	for _, edition := range []string{"5e", "5.5e"} {
		en, it := spellCatalog(t, edition, "en"), spellCatalog(t, edition, "it")
		for name, supplement := range supplements[edition]["spells"] {
			if en[name] == nil || it[name] == nil {
				t.Errorf("%s %s missing from source catalog", edition, name)
				continue
			}
			english, italian := Project(edition, "spells", en[name]), Project(edition, "spells", it[name])
			if len(supplement.Events) > 0 {
				for _, result := range []*v2.Mechanics{english, italian} {
					for i, event := range result.GetEvents() {
						event.Note = supplement.Events[i].Note
					}
				}
				if !proto.Equal(&v2.Mechanics{Events: english.Events}, &v2.Mechanics{Events: italian.Events}) {
					t.Errorf("%s %s has different events across locales", edition, name)
				}
			}
			if !proto.Equal(&v2.Mechanics{Modifiers: english.Modifiers, Choices: english.Choices}, &v2.Mechanics{Modifiers: italian.Modifiers, Choices: italian.Choices}) {
				t.Errorf("%s %s has different modifiers or choices across locales", edition, name)
			}
		}
	}
}

func TestSpellCastingAndDurationAlternatives(t *testing.T) {
	for _, edition := range []string{"5e", "5.5e"} {
		for _, locale := range []string{"en", "it"} {
			t.Run(edition+"/"+locale, func(t *testing.T) {
				catalog := spellCatalog(t, edition, locale)
				growth := Project(edition, "spells", catalog["plant-growth"]).GetActivations()
				if len(growth) != 2 || growth[0].GetEconomy() != "action" || growth[1].GetEconomy() != "long_cast" || growth[1].GetTime().GetQuantity() != 8 || growth[1].GetTime().GetUnit() != "hour" {
					t.Errorf("plant growth activations = %v", growth)
				}
				weird := Project(edition, "spells", catalog["weird"]).GetDuration()
				if weird.GetTime().GetQuantity() != 1 || weird.GetTime().GetUnit() != "minute" || !weird.GetUpTo() || !weird.GetConcentration() {
					t.Errorf("weird duration = %v", weird)
				}
				for _, name := range []string{"glyph-of-warding", "symbol"} {
					if d := Project(edition, "spells", catalog[name]).GetDuration(); d.GetKind() != "until_dispelled_or_triggered" {
						t.Errorf("%s duration = %v", name, d)
					}
				}
			})
		}
	}
}

func TestSleepSelectsCreaturesByHitPointPool(t *testing.T) {
	for _, locale := range []string{"en", "it"} {
		row := spellCatalog(t, "5e", locale)["sleep"]
		if row["damage"] != nil {
			t.Errorf("%s sleep source contains a damage roll", locale)
		}
		m := Project("5e", "spells", row)
		for _, event := range m.Events {
			for _, effect := range event.Effects {
				if effect.GetDamage() != nil {
					t.Errorf("%s sleep contains a damage effect", locale)
				}
			}
		}
		if len(m.Statistics) != 1 || m.Statistics[0].Statistic != "hit_point_pool" {
			t.Fatalf("%s sleep statistics = %v", locale, m.Statistics)
		}
		if n, ok := m.Statistics[0].Value.Number(map[string]int32{"slot_level": 2}, nil); !ok || n != 31.5 {
			t.Errorf("%s sleep pool = %v, %v", locale, n, ok)
		}
	}
}

func TestSpellRepeatedDamageAndEditionSpecificEffects(t *testing.T) {
	for _, edition := range []string{"5e", "5.5e"} {
		for _, locale := range []string{"en", "it"} {
			t.Run(edition+"/"+locale, func(t *testing.T) {
				catalog := spellCatalog(t, edition, locale)
				missile := Project(edition, "spells", catalog["magic-missile"])
				amount := missile.GetEvents()[0].GetEffects()[0].GetDamage().GetAmount()
				if n, ok := amount.Number(map[string]int32{"slot_level": 2}, nil); !ok || n != 14 {
					t.Errorf("magic missile total = %v, %v", n, ok)
				}
				growth := Project(edition, "spells", catalog["spike-growth"])
				if len(growth.GetEvents()) < 1 || growth.GetEvents()[0].GetWhen() != "each_5_ft_traveled_in_area" || growth.GetEvents()[0].GetEffects()[0].GetDamage().GetType() != "piercing" {
					t.Errorf("spike growth events = %v", growth.Events)
				}
				word := Project(edition, "spells", catalog["power-word-kill"])
				if len(word.Events) < 1 || word.Events[0].GetEffects()[0].GetEnd() != "life" {
					t.Errorf("power word kill events = %v", word.Events)
				}
				if edition == "5.5e" {
					counter := Project(edition, "spells", catalog["counterspell"])
					if len(counter.Events) != 1 || counter.Events[0].GetCheck().GetSave().GetAbility() != "con" || counter.Events[0].GetEffects()[0].GetEnd() != "casting" {
						t.Errorf("counterspell events = %v", counter.Events)
					}
				}
			})
		}
	}
}
