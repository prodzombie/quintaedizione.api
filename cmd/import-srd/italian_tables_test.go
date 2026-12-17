package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// Tables must be self-contained Markdown blocks so the reader can give
// each roll a row and keep the following prose outside the table.
func requireItalianMagicItemTable(t *testing.T, slug, heading, keys string) {
	t.Helper()
	data, err := os.ReadFile("../../data/srd/5e/it/5e-SRD-Magic-Items.json")
	if err != nil {
		t.Fatal(err)
	}
	var items []struct {
		Slug string   `json:"index"`
		Desc []string `json:"desc"`
	}
	if err := json.Unmarshal(data, &items); err != nil {
		t.Fatal(err)
	}
	for _, item := range items {
		if item.Slug != slug {
			continue
		}
		for _, block := range item.Desc {
			rows := strings.Split(block, "\n")
			if rows[0] != heading {
				continue
			}
			rolls := strings.Fields(keys)
			columns := strings.Count(heading, "|") - 1
			if len(rows) != len(rolls)+2 || rows[1] != strings.Repeat("| --- ", columns)+"|" {
				t.Fatalf("%s: expected one table with %d data rows and %d columns", slug, len(rolls), columns)
			}
			for i, row := range rows[2:] {
				cells := strings.Split(row, "|")
				if len(cells) != columns+2 || cells[0] != "" || cells[columns+1] != "" || strings.TrimSpace(cells[1]) != rolls[i] {
					t.Fatalf("%s: malformed row for %s", slug, rolls[i])
				}
				for _, value := range cells[1 : columns+1] {
					if strings.TrimSpace(value) == "" {
						t.Fatalf("%s: empty cell for %s", slug, rolls[i])
					}
				}
			}
			return
		}
	}
	t.Fatalf("%s: missing table headed %q", slug, heading)
}

func TestItalianFlyingCarpetTable(t *testing.T) {
	requireItalianMagicItemTable(t, "carpet-of-flying", "| d100 | Dimensioni | Capacità di trasporto | Velocità di volare |",
		"01–20 21–55 56–80 81–100")
}

func TestItalianValhallaHornTable(t *testing.T) {
	requireItalianMagicItemTable(t, "horn-of-valhalla", "| d100 | Tipo di corno | Berserker evocati | Requisiti |",
		"01–40 41–75 76–90 91–00")
}

func TestItalianPrayerBeadsTable(t *testing.T) {
	requireItalianMagicItemTable(t, "necklace-of-prayer-beads", "| d20 | Perla... | Incantesimo |",
		"01 02–05 06 07–12 13–18 19–20")
}

func TestItalianSpellScrollTable(t *testing.T) {
	requireItalianMagicItemTable(t, "spell-scroll", "| Livello dell'incantesimo | Rarità | CD Tiro Salvezza | Bonus di Attacco |",
		"Trucchetto 1° 2° 3° 4° 5° 6° 7° 8° 9°")
}

func TestItalianWandOfWonderTable(t *testing.T) {
	requireItalianMagicItemTable(t, "wand-of-wonder", "| d100 | Effetto |",
		"01–05 06–10 11–15 16–20 21–25 26–30 31–33 34–36 37–46 47–49 50–53 54–58 59–62 63–65 66–69 70–79 80–84 85–87 88–90 91–95 96–97 98–00")
}

func TestItalianApparatusLeverTable(t *testing.T) {
	requireItalianMagicItemTable(t, "apparatus-of-the-crab", "| Leva | Su | Giù |", "1 2 3 4 5 6 7 8 9 10")
}
