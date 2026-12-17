package main

import (
	"encoding/json"
	"os"
	"testing"
)

func TestItalianPoisonPricesUseMonetaryUnit(t *testing.T) {
	data, err := os.ReadFile("../../data/srd/5.5e/it/5e-SRD-Poisons.json")
	if err != nil {
		t.Fatal(err)
	}
	var records []struct {
		Slug     string `json:"index"`
		Name     string `json:"name"`
		Cost     int    `json:"cost"`
		CostUnit string `json:"cost_unit"`
	}
	if err := json.Unmarshal(data, &records); err != nil {
		t.Fatal(err)
	}
	want := map[string]struct {
		name string
		cost int
	}{
		"assassins-blood":    {"Sangue dell'assassino", 150},
		"burnt-othur-fumes":  {"Fumi di othur bruciato", 500},
		"crawler-mucus":      {"Muco di vermeiena", 200},
		"essence-of-ether":   {"Essenza di etere", 300},
		"malice":             {"Malizia", 250},
		"midnight-tears":     {"Lacrime di mezzanotte", 1500},
		"oil-of-taggit":      {"Olio di taggit", 400},
		"pale-tincture":      {"Tintura pallida", 250},
		"purple-worm-poison": {"Veleno di verme purpureo", 2000},
		"serpent-venom":      {"Veleno di serpente", 200},
		"spiders-sting":      {"Morso di ragno", 200},
		"torpor":             {"Torpore", 600},
		"truth-serum":        {"Siero della verità", 150},
		"wyvern-poison":      {"Veleno di viverna", 1200},
	}
	if len(records) != len(want) {
		t.Fatalf("Italian poison records = %d, want %d", len(records), len(want))
	}
	for _, record := range records {
		expected, ok := want[record.Slug]
		if !ok {
			t.Errorf("unexpected Italian poison %q", record.Slug)
			continue
		}
		if record.Name != expected.name || record.Cost != expected.cost || record.CostUnit != "mo" {
			t.Errorf("%s = (%q, %d, %q), want (%q, %d, %q)", record.Slug, record.Name, record.Cost, record.CostUnit, expected.name, expected.cost, "mo")
		}
		delete(want, record.Slug)
	}
	if len(want) != 0 {
		t.Errorf("Italian poison records missing from source: %v", want)
	}
}
