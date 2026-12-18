package main

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"
)

type catalogEntry struct {
	Index string
	Name  string
	Desc  string
}

func catalogRules(t *testing.T, edition, language string) map[string]catalogEntry {
	t.Helper()
	raw, err := os.ReadFile("../../data/srd/" + edition + "/" + language + "/5e-SRD-Rules.json")
	if err != nil {
		t.Fatal(err)
	}
	var entries []catalogEntry
	if err := json.Unmarshal(raw, &entries); err != nil {
		t.Fatal(err)
	}
	result := make(map[string]catalogEntry)
	for _, entry := range entries {
		if entry.Index == "" || result[entry.Index].Name != "" || entry.Name == "" {
			t.Fatalf("invalid or duplicate rule %q", entry.Index)
		}
		result[entry.Index] = entry
	}
	return result
}

func TestRulesGlossary(t *testing.T) {
	it, en := catalogRules(t, "5.5e", "it"), catalogRules(t, "5.5e", "en")
	for _, entries := range []map[string]catalogEntry{it, en} {
		count := 0
		for id, entry := range entries {
			if !strings.HasPrefix(id, "glossary-") {
				continue
			}
			count++
			if strings.TrimSpace(entry.Desc) == "" || it[id].Name == "" || en[id].Name == "" {
				t.Errorf("missing definition or translation for %s", id)
			}
			if strings.Contains(entry.Desc, "System Reference Document") || strings.Contains(entry.Desc, "\u00ad") {
				t.Errorf("PDF artifacts in %s", id)
			}
		}
		if count != 139 {
			t.Errorf("found %d glossary terms, want 139 in addition to the 15 conditions", count)
		}
	}
	for id, names := range map[string][2]string{
		"glossary-concentration":       {"Concentrazione", "Concentration"},
		"glossary-opportunity-attacks": {"Attacchi di opportunità", "Opportunity Attacks"},
		"glossary-cover":               {"Copertura", "Cover"},
	} {
		if it[id].Name != names[0] || en[id].Name != names[1] {
			t.Errorf("incorrect pair %s = %s / %s", id, it[id].Name, en[id].Name)
		}
	}
}

func TestSupplementRevisions(t *testing.T) {
	for edition, want := range map[string]string{
		"5e":   "2504d2a0abb0a4d491a939be4f17910a2dde0312570ab8d208080225ccf0a1f0",
		"5.5e": "8974902d109d6e63672d7c490bde9ccf052410503d9cfa768237154fbc5e3d87",
	} {
		source := sourceDataset{edition, "en", englishSourceRevision}
		if got := source.recordRevision(true); got != want {
			t.Errorf("%s PDF revision = %s, want %s", edition, got, want)
		}
		if got := source.recordRevision(false); got != englishSourceRevision {
			t.Errorf("%s upstream revision changed to %s", edition, got)
		}
	}
}

func TestGameplayChapters(t *testing.T) {
	it, en := catalogRules(t, "5.5e", "it"), catalogRules(t, "5.5e", "en")
	for _, id := range strings.Fields(`
		rhythm-of-play the-six-abilities d20-tests proficiency actions social-interaction exploration combat damage-and-healing
		choose-a-character-sheet create-your-character level-advancement starting-at-higher-levels multiclassing trinkets
		travel-pace creating-a-background curses-and-magical-contagions environmental-effects fear-and-mental-stress poison traps combat-encounters`) {
		for _, entry := range []catalogEntry{it[id], en[id]} {
			if entry.Desc == "" || strings.Contains(entry.Desc, "System Reference Document") || strings.Contains(entry.Desc, "\u00ad") {
				t.Errorf("missing or malformed %s chapter %q", id, entry.Name)
			}
			for _, block := range strings.Split(entry.Desc, "\n\n") {
				if !strings.HasPrefix(block, "| ") {
					continue
				}
				lines := strings.Split(block, "\n")
				for _, line := range lines {
					if !strings.HasSuffix(line, "|") || strings.Count(line, "|") != strings.Count(lines[0], "|") {
						t.Errorf("broken table in %s, row %q", entry.Name, line)
					}
				}
			}
		}
	}
	for _, tc := range []struct {
		entry catalogEntry
		text  string
	}{
		{it["proficiency"], "| Abilità | Caratteristica |"},
		{it["multiclassing"], "riserva di Dadi Vita"}, {it["travel-pace"], "### Terreno di viaggio"},
		{it["starting-at-higher-levels"], "### Equipaggiamento di partenza a livelli superiori"},
		{it["combat"], "## Copertura"}, {it["combat"], "i gradi non sono cumulativi"},
		{en["combat"], "## Cover"}, {it["trinkets"], "| 00 |"}, {en["trinkets"], "| 00 |"},
	} {
		if !strings.Contains(tc.entry.Desc, tc.text) {
			t.Errorf("%s missing %q", tc.entry.Name, tc.text)
		}
	}
}

func TestEnglishRulesRestoreWordsSplitAtLineBreaks(t *testing.T) {
	rules := catalogRules(t, "5.5e", "en")
	for slug, phrase := range map[string]string{
		"glossary-influence":     "feels willing",
		"level-advancement":      "Lightning Bolt",
		"fear-and-mental-stress": "has the Frightened,",
	} {
		if !strings.Contains(rules[slug].Desc, phrase) {
			t.Errorf("%s missing %q", slug, phrase)
		}
	}
}

func Test2014CharacterRules(t *testing.T) {
	it, en := catalogRules(t, "5e", "it"), catalogRules(t, "5e", "en")
	for id, names := range map[string][2]string{
		"alignment-in-the-multiverse": {"Gli allineamenti nel multiverso", "Alignment in the Multiverse"},
		"languages":                   {"Linguaggi", "Languages"},
		"multiclassing":               {"Multiclasse", "Multiclassing"},
		"gaining-inspiration":         {"Ottenere ispirazione", "Gaining Inspiration"},
	} {
		if it[id].Name != names[0] || en[id].Name != names[1] || len(it[id].Desc) < 150 || len(en[id].Desc) < 150 {
			t.Errorf("missing 2014 rule %s", id)
		}
	}
	for _, entry := range []catalogEntry{it["multiclassing"], en["multiclassing"]} {
		if !strings.Contains(entry.Desc, "| 20") {
			t.Errorf("%s missing spell slots at level 20", entry.Name)
		}
	}
}

func catalogItems(t *testing.T, edition, language, resource string) map[string]map[string]any {
	t.Helper()
	raw, err := os.ReadFile("../../data/srd/" + edition + "/" + language + "/5e-SRD-" + resource + ".json")
	if err != nil {
		t.Fatal(err)
	}
	var rows []map[string]any
	if err := json.Unmarshal(raw, &rows); err != nil {
		t.Fatal(err)
	}
	items := make(map[string]map[string]any)
	for _, row := range rows {
		key := row["index"].(string)
		if key == "" || items[key] != nil || row["name"] == "" {
			t.Fatalf("invalid or duplicate item %q", key)
		}
		items[key] = row
	}
	return items
}

func TestMountsVehiclesAndExpenses(t *testing.T) {
	for _, lang := range []string{"it", "en"} {
		equipment := catalogItems(t, "5.5e", lang, "Equipment")
		categories := catalogItems(t, "5.5e", lang, "Equipment-Categories")
		for group, ids := range map[string]string{
			"mounts-and-other-animals":         "camel riding-horse warhorse draft-horse elephant mastiff mule pony",
			"tack-and-drawn-vehicles":          "chariot cart wagon carriage feed-per-day saddle-riding saddle-exotic saddle-military sled stabling-per-day",
			"airborne-and-waterborne-vehicles": "rowboat keelboat airship galley sailing-ship warship longship",
			"lifestyle-expenses":               "wretched squalid poor modest comfortable wealthy aristocratic",
		} {
			members := map[string]bool{}
			refs, _ := categories[group]["equipment"].([]any)
			for _, ref := range refs {
				members[ref.(map[string]any)["index"].(string)] = true
			}
			for _, id := range strings.Fields(ids) {
				item := equipment[id]
				if item["cost"] == nil || !members[id] || item["equipment_categories"] == nil {
					t.Errorf("missing %s/%s in %s", lang, id, group)
				}
			}
		}
		for id, field := range map[string]string{"pony": "capacity", "saddle-riding": "weight", "airship": "speed", "modest": "description"} {
			if equipment[id][field] == nil {
				t.Errorf("%s/%s missing %s", lang, id, field)
			}
		}
	}
}

func TestVariableEquipment(t *testing.T) {
	for _, lang := range []string{"it", "en"} {
		equipment := catalogItems(t, "5.5e", lang, "Equipment")
		for _, id := range strings.Fields("gaming-set musical-instrument arcane-focus druidic-focus holy-symbol ammunition spell-scroll") {
			desc, _ := equipment[id]["description"].(string)
			if desc == "" || strings.Contains(desc, "\u00ad") || len(desc) > 1100 {
				t.Errorf("missing or malformed %s/%s description", lang, id)
			}
		}
		if text, _ := equipment["ammunition"]["description"].(string); strings.Count(text, "\n|") != 7 {
			t.Errorf("%s ammunition must include the five price rows", lang)
		}
	}
}

func TestOctopus(t *testing.T) {
	for lang, name := range map[string]string{"it": "Piovra", "en": "Octopus"} {
		monsters := catalogItems(t, "5.5e", lang, "Monsters")
		octopus := monsters["octopus"]
		if octopus["name"] != name || octopus["hit_points"] != float64(3) || octopus["challenge_rating"] != float64(0) ||
			octopus["xp"] != float64(10) || octopus["reactions"] == nil || monsters["giant-octopus"]["hit_points"] != float64(45) {
			t.Errorf("%s must have both octopus stat blocks", lang)
		}
	}
}

func Test2014MagicItemSupplements(t *testing.T) {
	for lang, hp := range map[string]string{"it": "metà dei punti ferita massimi", "en": "half the hit point maximum"} {
		items := catalogItems(t, "5e", lang, "Magic-Items")
		for id, phrase := range map[string]string{"shield": "+3", "avatar-of-death": hp, "giant-fly": "19 (3d10 + 3)"} {
			body, _ := json.Marshal(items[id]["desc"])
			if !strings.Contains(string(body), phrase) || items[id]["equipment_category"] == nil {
				t.Errorf("missing %s/%s details", lang, id)
			}
		}
	}
}

func TestRuleCrossReferences(t *testing.T) {
	link := regexp.MustCompile(`\]\(/api/2024/(rules|conditions)/([a-z0-9-]+)\)`)
	for _, lang := range []string{"it", "en"} {
		rules := catalogRules(t, "5.5e", lang)
		conditions := catalogItems(t, "5.5e", lang, "Conditions")
		for _, rule := range rules {
			for _, m := range link.FindAllStringSubmatch(rule.Desc, -1) {
				if m[1] == "rules" && (rules[m[2]].Name == "" || rule.Index == m[2]) || m[1] == "conditions" && conditions[m[2]] == nil {
					t.Errorf("broken cross-reference in %s/%s to %s", lang, rule.Index, m[2])
				}
			}
		}
		if !strings.Contains(rules["glossary-concentration"].Desc, "(/api/2024/conditions/incapacitated)") ||
			!strings.Contains(rules["glossary-ability-check"].Desc, "(/api/2024/rules/d20-tests)") {
			t.Errorf("%s glossary is missing references to conditions or chapters", lang)
		}
	}
}
