package main

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestItalianMagicItemHeadings(t *testing.T) {
	source, err := os.ReadFile("../../data/srd/5e/it/5e-SRD-Magic-Items.json")
	if err != nil {
		t.Fatal(err)
	}
	var items []struct {
		Index string
		Desc  []string
	}
	if err := json.Unmarshal(source, &items); err != nil {
		t.Fatal(err)
	}
	broken := regexp.MustCompile(`\*\* [A-Z][^*\n]{1,60}\*\*|\*\*_[A-Za-z]`)
	for _, item := range items {
		for _, paragraph := range item.Desc {
			if label := broken.FindString(paragraph); label != "" {
				t.Errorf("%s has a split label %q", item.Index, label)
			}
		}
	}
}

func TestItalianMagicItemNamesUseContinuousEmphasis(t *testing.T) {
	source, err := os.ReadFile("../../data/srd/5e/it/5e-SRD-Magic-Items.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, phrase := range []string{
		"*frecce assassine dei draghi blu*", "*individuazione dei pensieri*",
		"*cintura della forza dei giganti*", "*guanti del potere orchesco*",
		"*camuffare se stesso*", "*forma eterea*", "*individuazione del bene e del male*",
	} {
		if !strings.Contains(string(source), phrase) {
			t.Errorf("broken reference %q", phrase)
		}
	}
	if fragment := regexp.MustCompile(`[[:alpha:]]\*\*[[:alpha:]]`).Find(source); fragment != nil {
		t.Errorf("split name near %s", fragment)
	}
}

func TestItalianFeatureNamesKeepWholeWords(t *testing.T) {
	for _, kind := range []string{"Features", "Subclasses"} {
		source, err := os.ReadFile("../../data/srd/5.5e/it/5e-SRD-" + kind + ".json")
		if err != nil {
			t.Fatal(err)
		}
		for _, fragment := range []string{"trac **ciante", "cac **ciatore", "strego** _ **neria"} {
			if strings.Contains(string(source), fragment) {
				t.Errorf("%s splits the word at %s", kind, fragment)
			}
		}
	}
}

func TestItalianSpellcastingExamples(t *testing.T) {
	source, err := os.ReadFile("../../data/srd/5e/it/5e-SRD-Classes.json")
	if err != nil {
		t.Fatal(err)
	}
	var classes []struct {
		Index        string
		Spellcasting struct{ Info []struct{ Desc []string } }
	}
	if err := json.Unmarshal(source, &classes); err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"wizard": "quattro slot incantesimo di 1° livello e due di 2° livello", "warlock": "un nuovo incantesimo da warlock di 1°, 2° o 3° livello"}
	for _, c := range classes {
		if example, ok := want[c.Index]; ok {
			for _, info := range c.Spellcasting.Info {
				if strings.Contains(strings.Join(info.Desc, " "), example) {
					delete(want, c.Index)
				}
			}
		}
	}
	if len(want) != 0 {
		t.Errorf("missing Italian examples: %v", want)
	}
}

func TestItalianTalismanAttunement(t *testing.T) {
	source, err := os.ReadFile("../../data/srd/5e/it/5e-SRD-Magic-Items.json")
	if err != nil {
		t.Fatal(err)
	}
	var items []struct {
		Index string
		Desc  []string
	}
	if err := json.Unmarshal(source, &items); err != nil {
		t.Fatal(err)
	}
	alignments := map[string]string{"talisman-of-pure-good": "buono", "talisman-of-ultimate-evil": "malvagio"}
	for _, item := range items {
		if a, ok := alignments[item.Index]; ok && len(item.Desc) > 0 && strings.Contains(item.Desc[0], "richiede sintonia con una creatura di allineamento "+a) {
			delete(alignments, item.Index)
		}
	}
	if len(alignments) != 0 {
		t.Errorf("missing Italian alignment restrictions: %v", alignments)
	}
}

func TestItalianXornResistances(t *testing.T) {
	source, err := os.ReadFile("../../data/srd/5e/it/5e-SRD-Monsters.json")
	if err != nil {
		t.Fatal(err)
	}
	var monsters []struct {
		Index       string
		Resistances []string `json:"damage_resistances"`
	}
	if err := json.Unmarshal(source, &monsters); err != nil {
		t.Fatal(err)
	}
	for _, m := range monsters {
		if m.Index == "xorn" && strings.Join(m.Resistances, " ") == "perforanti e taglienti da attacchi non magici non adamantini" {
			return
		}
	}
	t.Error("missing Italian resistance with its nonmagical and adamantine exceptions")
}
