package main

import (
	"slices"
	"strings"
	"testing"
)

type spellResolution struct {
	AttackType   string
	SavingThrows [][2]string
}

func spellResolutions(t *testing.T, edition, language string) map[string]spellResolution {
	t.Helper()
	items := catalogItems(t, edition, language, "Spells")
	result := make(map[string]spellResolution, len(items))
	for slug, item := range items {
		attack, _ := item["attack_type"].(string)
		result[slug] = spellResolution{attack, spellSavingThrows(t, item)}
	}
	return result
}

func TestSpellResolutionAcrossLanguages(t *testing.T) {
	for _, edition := range []string{"5e", "5.5e"} {
		en, it := spellResolutions(t, edition, "en"), spellResolutions(t, edition, "it")
		for slug, resolution := range en {
			if actual, ok := it[slug]; !ok || actual.AttackType != resolution.AttackType || !slices.Equal(actual.SavingThrows, resolution.SavingThrows) {
				t.Errorf("%s %s: mismatched spell attack or saves: %v and %v", edition, slug, resolution, actual)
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
		saves := spells[slug].SavingThrows
		if len(saves) == 0 || saves[0] != want {
			t.Errorf("%s: saving throws = %v, want first save %v", slug, saves, want)
		}
	}
}

func spellSavingThrows(t *testing.T, item map[string]any) [][2]string {
	t.Helper()
	var saves [][2]string
	additional, _ := item["additional_saving_throws"].([]any)
	if item["dc"] == nil && len(additional) == 0 {
		return nil
	}

	triggers := map[string]bool{}
	for _, entry := range append([]any{item["dc"]}, additional...) {
		save, ok := entry.(map[string]any)
		if !ok {
			t.Errorf("invalid saving throw %v", entry)
			continue
		}
		ability, _ := save["dc_type"].(map[string]any)
		index, _ := ability["index"].(string)
		success, _ := save["dc_success"].(string)
		if len(additional) > 0 {
			trigger, _ := save["trigger"].(string)
			trigger = strings.TrimSpace(trigger)
			if trigger == "" || triggers[trigger] {
				t.Errorf("spell %v: missing or repeated trigger %q", item["index"], trigger)
			}
			triggers[trigger] = true
			if index == "" || !slices.Contains([]string{"none", "half", "other", "ends"}, success) {
				t.Errorf("spell %v: invalid saving throw %v", item["index"], save)
			}
		}
		saves = append(saves, [2]string{index, success})
	}
	return saves
}

func TestSpellsWithDistinctSavingThrows(t *testing.T) {
	for _, edition := range []string{"5e", "5.5e"} {
		spells := spellResolutions(t, edition, "en")
		expected := map[string][][2]string{
			"wall-of-ice":    {{"dex", "half"}, {"con", "half"}},
			"sunburst":       {{"con", "half"}, {"con", "ends"}},
			"prismatic-wall": {{"con", "none"}, {"dex", "other"}, {"con", "other"}, {"wis", "other"}},
			"earthquake":     {{"dex", "none"}, {"dex", "none"}, {"dex", "half"}},
		}
		if edition == "5e" {
			expected["earthquake"] = append([][2]string{{"con", "none"}}, expected["earthquake"]...)
			expected["sleet-storm"] = [][2]string{{"dex", "none"}, {"con", "none"}}
			expected["symbol"] = [][2]string{{"con", "half"}, {"con", "none"}, {"wis", "none"}, {"cha", "none"}, {"int", "none"}, {"con", "none"}, {"wis", "none"}, {"wis", "none"}}
		} else {
			expected["antipathy-sympathy"] = [][2]string{{"wis", "none"}, {"wis", "ends"}}
			expected["arcane-hand"] = [][2]string{{"str", "none"}, {"dex", "none"}}
			if spells["arcane-hand"].AttackType != "melee" {
				t.Error("arcane hand must retain its melee attack")
			}
			expected["symbol"] = [][2]string{{"con", "half"}, {"wis", "none"}, {"wis", "none"}, {"con", "none"}, {"wis", "none"}, {"wis", "none"}}
			expected["tsunami"] = [][2]string{{"str", "half"}, {"str", "none"}}
		}
		for slug, want := range expected {
			if got := spells[slug].SavingThrows; !slices.Equal(got, want) {
				t.Errorf("%s %s: saving throws = %v, want %v", edition, slug, got, want)
			}
		}
	}
}
