package main

import (
	"slices"
	"strings"
	"testing"
)

func Test2014MonsterActionCosts(t *testing.T) {
	for i, language := range []string{"en", "it"} {
		monsters := catalogItems(t, "5e", language, "Monsters")
		contains := func(group any, name string) bool {
			actions, _ := group.([]any)
			return slices.ContainsFunc(actions, func(a any) bool { return a.(map[string]any)["name"] == name })
		}
		for _, tc := range []struct {
			slug  string
			name  [2]string
			group string
		}{
			{"goblin", [2]string{"Nimble Escape", "Fuga agile"}, "bonus_actions"},
			{"doppelganger", [2]string{"Shapechanger", "Mutaforma"}, "actions"},
			{"phase-spider", [2]string{"Ethereal Jaunt", "Transizione eterea"}, "bonus_actions"},
			{"will-o-wisp", [2]string{"Consume Life", "Assorbire vita"}, "bonus_actions"},
		} {
			m, name := monsters[tc.slug], tc.name[i]
			if !contains(m[tc.group], name) || contains(m["special_abilities"], name) {
				t.Errorf("%s %s: %q must be in %s only", language, tc.slug, name, tc.group)
			}
		}
		for _, tc := range []struct {
			slug  string
			trait [2]string
		}{
			{"lion", [2]string{"Pounce", "Balzo"}},
			{"elephant", [2]string{"Trampling Charge", "Carica travolgente"}},
			{"will-o-wisp", [2]string{"Variable Illumination", "Illuminazione variabile"}},
		} {
			m, name := monsters[tc.slug], tc.trait[i]
			bonus, _ := m["bonus_actions"].([]any)
			if !contains(m["special_abilities"], name) || !slices.ContainsFunc(bonus, func(a any) bool {
				action := a.(map[string]any)
				return strings.Contains(action["name"].(string), name) && strings.Contains(action["desc"].(string), name)
			}) {
				t.Errorf("%s %s: trait and conditional bonus action must be linked by %q", language, tc.slug, name)
			}
		}
	}
}
