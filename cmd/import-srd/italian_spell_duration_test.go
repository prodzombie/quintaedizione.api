package main

import (
	"regexp"
	"strings"
	"testing"
)

func TestItalian2014SpellDurations(t *testing.T) {
	spells := catalogItems(t, "5e", "it", "Spells")
	duration := regexp.MustCompile(`^(?:(?:Concentrazione, fino a |Fino a )?(?:[0-9]+|un) (?:round|minut[oi]|or[ae]|giorn[oi]|ann[oi])|Istantanea|Speciale|Finché non viene dissolto(?: o innescato)?)\.?$`)
	for slug, spell := range spells {
		if text, ok := spell["duration"].(string); !ok || !duration.MatchString(text) {
			t.Errorf("%s has duplicated effect text in duration", slug)
		}
	}
	for _, slug := range []string{"animal-friendship", "heroism"} {
		if text, _ := spells[slug]["higher_level"].([]any); len(text) != 1 || !strings.Contains(text[0].(string), "2° livello") {
			t.Errorf("%s lost its higher-level rule", slug)
		}
	}
	desc := spells["reincarnate"]["desc"].([]any)
	if !strings.Contains(desc[1].(string), "d100 e consulta la tabella seguente") || !strings.Contains(desc[2].(string), "| d100 | Razza |") {
		t.Error("reincarnation lost its rule for determining the new form")
	}
}
