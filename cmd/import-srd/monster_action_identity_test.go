package main

import (
	"reflect"
	"testing"
)

func TestMonsterActionIdentities(t *testing.T) {
	for _, edition := range []string{"5e", "5.5e"} {
		var first map[string][]string
		for _, language := range []string{"en", "it"} {
			monsters := catalogItems(t, edition, language, "Monsters")
			translations := make(map[string][]string)
			for slug, monster := range monsters {
				ids := make(map[string]bool)
				spells := make(map[string]bool)
				for _, group := range []string{"actions", "special_abilities", "bonus_actions", "reactions", "legendary_actions"} {
					actions, _ := monster[group].([]any)
					for _, entry := range actions {
						action := entry.(map[string]any)
						id, _ := action["id"].(string)
						if id == "" || ids[id] {
							t.Fatalf("%s/%s/%s invalid or repeated action id %q", edition, language, slug, id)
						}
						translations[slug] = append(translations[slug], id)
						ids[id] = true
						casting, _ := action["spellcasting"].(map[string]any)
						refs, _ := casting["spells"].([]any)
						for _, ref := range refs {
							spells[ref.(map[string]any)["slug"].(string)] = true
						}
					}
				}
				actions, _ := monster["actions"].([]any)
				translations[slug] = append(translations[slug], monsterActionTargets(t, actions, ids, spells)...)
			}
			if first == nil {
				first = translations
			} else if !reflect.DeepEqual(first, translations) {
				t.Fatalf("%s action references disagree between translations", edition)
			}
		}
	}
}

func monsterActionTargets(t *testing.T, value any, ids, spells map[string]bool) []string {
	t.Helper()
	var refs []string
	switch v := value.(type) {
	case []any:
		for _, entry := range v {
			refs = append(refs, monsterActionTargets(t, entry, ids, spells)...)
		}
	case map[string]any:
		if name, ok := v["action_name"].(string); ok {
			id, _ := v["action_id"].(string)
			spell, _ := v["spell_slug"].(string)
			if ids[id] && spell == "" {
				refs = append(refs, id)
			} else if spells[spell] && id == "" {
				refs = append(refs, "spell:"+spell)
			} else {
				t.Errorf("action reference %q has invalid destination %q/%q", name, id, spell)
			}
		}
		for _, field := range []string{"actions", "action_options", "from", "options", "items"} {
			refs = append(refs, monsterActionTargets(t, v[field], ids, spells)...)
		}
	}
	return refs
}
