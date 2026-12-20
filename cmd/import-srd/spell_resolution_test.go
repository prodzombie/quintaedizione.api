package main

import "testing"

type spellResolution struct {
	AttackType, Ability, Success string
}

func spellResolutions(t *testing.T, edition, language string) map[string]spellResolution {
	t.Helper()
	items := catalogItems(t, edition, language, "Spells")
	result := make(map[string]spellResolution, len(items))
	for slug, item := range items {
		attack, _ := item["attack_type"].(string)
		dc, _ := item["dc"].(map[string]any)
		ability, _ := dc["dc_type"].(map[string]any)
		index, _ := ability["index"].(string)
		success, _ := dc["dc_success"].(string)
		result[slug] = spellResolution{attack, index, success}
	}
	return result
}

func TestSpellResolutionAcrossLanguages(t *testing.T) {
	for _, edition := range []string{"5e", "5.5e"} {
		en, it := spellResolutions(t, edition, "en"), spellResolutions(t, edition, "it")
		for slug, resolution := range en {
			if actual, ok := it[slug]; !ok || actual != resolution {
				t.Errorf("%s %s: mismatched spell attack or save", edition, slug)
			}
		}
		if len(en) != len(it) {
			t.Errorf("%s: catalog lengths differ", edition)
		}
	}
}

func Test2014SpellResolution(t *testing.T) {
	spells := spellResolutions(t, "5e", "en")
	for slug, want := range map[string]string{
		"arcane-hand": "melee", "dispel-evil-and-good": "melee",
		"flame-blade": "melee", "scorching-ray": "ranged",
	} {
		if got := spells[slug].AttackType; got != want {
			t.Errorf("%s: attack type = %q, want %q", slug, got, want)
		}
	}
	for slug, want := range map[string][2]string{
		"antipathy-sympathy": {"wis", "none"}, "call-lightning": {"dex", "half"},
		"detect-thoughts": {"wis", "other"}, "flaming-sphere": {"dex", "half"},
		"forcecage": {"cha", "other"}, "glyph-of-warding": {"dex", "half"},
		"holy-aura": {"con", "none"}, "irresistible-dance": {"wis", "other"},
		"levitate": {"con", "none"}, "power-word-stun": {"con", "other"},
		"sanctuary": {"wis", "other"}, "seeming": {"cha", "none"},
		"spirit-guardians": {"wis", "half"}, "true-polymorph": {"wis", "none"},
		"wall-of-stone": {"dex", "other"}, "web": {"dex", "none"},
		"zone-of-truth": {"cha", "none"},
	} {
		spell := spells[slug]
		if got := [2]string{spell.Ability, spell.Success}; got != want {
			t.Errorf("%s: save = %v, want %v", slug, got, want)
		}
	}
}
