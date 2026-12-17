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
