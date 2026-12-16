package outbound

import (
	"strings"
	"testing"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestD10SelectsFirstShortFactForNoncombatReferences(t *testing.T) {
	cases := []struct {
		kind                 string
		data                 bson.M
		wantLabel, wantValue string
	}{
		{"classes", bson.M{"hit_die": 12, "desc": "Long prose"}, "Dado vita", "12"},
		{"equipment", bson.M{"cost": "2 mo", "equipment_category": bson.M{"name": "Armi"}}, "Costo", "2 mo"},
		{"rules", bson.M{"category": "Combattimento"}, "Categoria", "Combattimento"},
	}
	for _, tc := range cases {
		t.Run(tc.kind, func(t *testing.T) {
			facts := quickFacts(tc.kind, tc.data)
			if len(facts) != 1 || facts[0].Label != tc.wantLabel || facts[0].Value != tc.wantValue {
				t.Fatalf("quickFacts = %#v; want %s=%s", facts, tc.wantLabel, tc.wantValue)
			}
		})
	}
}

func TestD11KeepsHigherLevelTextInItsOwnSection(t *testing.T) {
	sections := visibleSections(bson.M{"desc": bson.A{"Effetto principale."}, "higher_level": bson.A{"Ai livelli superiori, aumenta."}})
	if len(sections) != 2 || sections[0].ID != "description" || sections[0].Text != "Effetto principale." || sections[1].ID != "higher-level" || sections[1].Text != "Ai livelli superiori, aumenta." {
		t.Fatalf("sections = %#v; want separate original paragraphs", sections)
	}
}

func TestD12IncludesMonsterActionHeadingAndWording(t *testing.T) {
	sections := visibleSections(bson.M{"bonus_actions": bson.A{bson.M{"name": "Fuga agile", "desc": "Il goblin effettua l'azione di Disimpegno o Nascondersi."}}})
	if len(sections) != 1 || sections[0].ID != "bonus-actions/fuga-agile" || sections[0].Heading != "Fuga agile" || sections[0].Text != "Il goblin effettua l'azione di Disimpegno o Nascondersi." {
		t.Fatalf("sections = %#v; want action text", sections)
	}
}

func TestD14PreservesNestedVisibleParagraphsWithoutIdentifiers(t *testing.T) {
	data := bson.M{"options": bson.A{bson.M{"index": "technical-option-id", "name": "Opzione scelta", "desc": bson.A{"Primo paragrafo.", "Secondo paragrafo."}, "note": "Nota visibile."}}}
	sections := visibleSections(data)
	if len(sections) != 1 || sections[0].Heading != "Opzione scelta" || sections[0].Text != "Primo paragrafo.\nSecondo paragrafo.\nNota visibile." || strings.Contains(sections[0].Text, "technical-option-id") {
		t.Fatalf("sections = %#v", sections)
	}
}
