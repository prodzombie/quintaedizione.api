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
