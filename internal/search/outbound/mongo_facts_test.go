package outbound

import (
	"reflect"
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

func TestD10ProjectsAbilityScoreFullNameAsAFact(t *testing.T) {
	facts := quickFacts("ability-scores", bson.M{"name": "FOR", "full_name": "Forza"})
	if len(facts) != 1 || facts[0].Label != "Caratteristica" || facts[0].Value != "Forza" {
		t.Fatalf("ability score facts = %#v; want Caratteristica=Forza", facts)
	}
}

func TestD10ShowsSkillsAbilityScoreAsAFact(t *testing.T) {
	facts := quickFacts("skills", bson.M{"ability_score": bson.M{"name": "DES"}})
	if len(facts) != 1 || facts[0].Label != "Caratteristica" || facts[0].Value != "DES" {
		t.Fatalf("skill facts = %#v; want Caratteristica=DES", facts)
	}
}

func TestD10ShowsBackgroundGrantedFeatAsAFact(t *testing.T) {
	facts := quickFacts("backgrounds", bson.M{"feat": bson.M{"name": "Iniziato alla magia", "note": "Chierico"}})
	if len(facts) != 1 || facts[0].Label != "Talento" || facts[0].Value != "Iniziato alla magia" {
		t.Fatalf("background facts = %#v; want Talento=Iniziato alla magia", facts)
	}
}

func TestD10ShowsFeatTypeAsAFact(t *testing.T) {
	facts := quickFacts("feats", bson.M{"type": "origin"})
	if len(facts) != 1 || facts[0].Label != "Tipo" || facts[0].Value != "origin" {
		t.Fatalf("feat facts = %#v; want Tipo=origin", facts)
	}
}

func TestD10PreservesExplicitLanguageRarity(t *testing.T) {
	for _, tc := range []struct {
		name string
		data bson.M
		want string
	}{
		{"explicitly common", bson.M{"is_rare": false}, "No"},
		{"rare", bson.M{"is_rare": true}, "Sì"},
		{"missing rarity", bson.M{}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			facts := quickFacts("languages", tc.data)
			if tc.want == "" {
				if len(facts) != 0 {
					t.Fatalf("missing rarity facts = %#v; want none", facts)
				}
				return
			}
			if len(facts) != 1 || facts[0].Label != "Rara" || facts[0].Value != tc.want {
				t.Fatalf("language facts = %#v; want Rara=%s", facts, tc.want)
			}
		})
	}
}

func TestD10ShowsAlignmentAbbreviationAsAFact(t *testing.T) {
	facts := quickFacts("alignments", bson.M{"abbreviation": "LB"})
	if len(facts) != 1 || facts[0].Label != "Sigla" || facts[0].Value != "LB" {
		t.Fatalf("alignment facts = %#v; want Sigla=LB", facts)
	}
}

func TestD14IncludesBackgroundFeatureDescription(t *testing.T) {
	sections := visibleSections(bson.M{"feature": bson.M{"name": "Rifugio dei Fedeli", "desc": bson.A{"Il tempio offre cura gratuita.", "I fedeli forniscono sostegno."}}})
	if len(sections) != 1 || sections[0].ID != "feature/rifugio-dei-fedeli" || sections[0].Heading != "Rifugio dei Fedeli" || sections[0].Text != "Il tempio offre cura gratuita.\nI fedeli forniscono sostegno." {
		t.Fatalf("background sections = %#v", sections)
	}
}

func TestD14IncludesBackgroundFeatNote(t *testing.T) {
	sections := visibleSections(bson.M{"feat": bson.M{"name": "Iniziato alla magia", "note": "Chierico"}})
	if len(sections) != 1 || sections[0].ID != "feat/iniziato-alla-magia" || sections[0].Heading != "Iniziato alla magia" || sections[0].Text != "Chierico" {
		t.Fatalf("background feat sections = %#v", sections)
	}
}

func TestD14ExposesAncestryNarrativesAsSearchSections(t *testing.T) {
	sections := visibleSections(bson.M{
		"age":              "Matura a vent'anni.",
		"alignment":        "Tende al bene.",
		"language_desc":    "Parla Comune.",
		"size_description": "È di taglia Media.",
	})
	want := []struct{ id, heading, text string }{
		{"age", "Età", "Matura a vent'anni."},
		{"alignment", "Allineamento", "Tende al bene."},
		{"language-description", "Lingue", "Parla Comune."},
		{"size-description", "Taglia", "È di taglia Media."},
	}
	if len(sections) != len(want) {
		t.Fatalf("ancestry sections = %#v", sections)
	}
	for i, section := range sections {
		if section.ID != want[i].id || section.Heading != want[i].heading || section.Text != want[i].text {
			t.Errorf("ancestry section %d = %#v; want %#v", i, section, want[i])
		}
	}
}

func TestD14ExposesEquipmentNotesAndSpecialRules(t *testing.T) {
	sections := visibleSections(bson.M{
		"notes":   bson.A{"Due mani (eccetto in sella)"},
		"special": bson.A{"Una rete trattiene la creatura colpita."},
	})
	want := []struct{ id, heading, text string }{
		{"notes", "Note", "Due mani (eccetto in sella)"},
		{"special", "Speciale", "Una rete trattiene la creatura colpita."},
	}
	if len(sections) != len(want) {
		t.Fatalf("equipment sections = %#v", sections)
	}
	for i, section := range sections {
		if section.ID != want[i].id || section.Heading != want[i].heading || section.Text != want[i].text {
			t.Errorf("equipment section %d = %#v; want %#v", i, section, want[i])
		}
	}
}

func TestD14IncludesUnnamedChoiceDescriptions(t *testing.T) {
	sections := visibleSections(bson.M{
		"options": bson.A{bson.M{"desc": "Descrizione dell'opzione."}},
		"choices": bson.A{bson.M{"description": "Descrizione della scelta."}},
	})
	want := []struct{ id, heading, text string }{
		{"options/0", "Opzione", "Descrizione dell'opzione."},
		{"choices/0", "Scelta", "Descrizione della scelta."},
	}
	if len(sections) != len(want) {
		t.Fatalf("choice sections = %#v", sections)
	}
	for i, section := range sections {
		if section.ID != want[i].id || section.Heading != want[i].heading || section.Text != want[i].text {
			t.Errorf("choice section %d = %#v; want %#v", i, section, want[i])
		}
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

func TestD14OrdersAllNestedSectionSourcesDeterministically(t *testing.T) {
	data := bson.M{
		"proficiency_choices":        bson.A{bson.M{"name": "Second choice", "desc": "B"}, bson.M{"name": "First choice", "note": "A"}},
		"starting_equipment_options": bson.A{bson.M{"name": "Starting gear", "desc": "C"}},
	}
	sections := visibleSections(data)
	wantIDs := []string{"proficiency_choices/0/second-choice", "proficiency_choices/1/first-choice", "starting_equipment_options/0/starting-gear"}
	if len(sections) != len(wantIDs) {
		t.Fatalf("got %d sections, want %#v: %#v", len(sections), wantIDs, sections)
	}
	seen := map[string]bool{}
	for i, section := range sections {
		if section.ID != wantIDs[i] || seen[section.ID] {
			t.Fatalf("section %d = %#v; want unique ID %q", i, section, wantIDs[i])
		}
		seen[section.ID] = true
	}
	other := visibleSections(bson.M{"starting_equipment_options": bson.A{bson.M{"name": "Starting gear", "desc": "C"}}, "proficiency_choices": bson.A{bson.M{"name": "Second choice", "desc": "B"}, bson.M{"name": "First choice", "note": "A"}}})
	if !reflect.DeepEqual(sections, other) {
		t.Fatalf("section order depends on BSON map iteration: %#v vs %#v", sections, other)
	}
}

func TestD11UsesOneDescriptionLocatorWhenBothFieldsExist(t *testing.T) {
	sections := visibleSections(bson.M{"desc": "Main text.", "description": "Alternate text."})
	if len(sections) != 1 || sections[0].ID != "description" || sections[0].Text != "Main text.\nAlternate text." {
		t.Fatalf("sections = %#v; want one complete description section", sections)
	}
}

func TestD10ProjectsStructuredCostAndAttunementWithoutRepeatingNames(t *testing.T) {
	cost := quickFacts("equipment", bson.M{"cost": bson.M{"quantity": 2, "unit": "gp"}, "equipment_category": bson.M{"name": "Armi"}})
	if len(cost) != 1 || cost[0].Label != "Costo" || cost[0].Value != "2 gp" {
		t.Fatalf("cost fact = %#v", cost)
	}
	attunement := quickFacts("magic-items", bson.M{"attunement": true})
	if len(attunement) != 1 || attunement[0].Label != "Sintonizzazione" || attunement[0].Value != "Richiesta" {
		t.Fatalf("attunement fact = %#v", attunement)
	}
	category := quickFacts("equipment-categories", bson.M{"name": "Equipaggiamento d'avventura"})
	if len(category) != 0 {
		t.Fatalf("category repeats its own title: %#v", category)
	}
	prose := quickFacts("rules", bson.M{"desc": "Long rule paragraph."})
	if len(prose) != 0 {
		t.Fatalf("prose used as a quick fact: %#v", prose)
	}
}

func TestPoisonSearchCostIncludesOptionalUnit(t *testing.T) {
	withUnit := quickFacts("poisons", bson.M{"cost": 150, "cost_unit": "mo"})
	if len(withUnit) != 1 || withUnit[0].Label != "Costo" || withUnit[0].Value != "150 mo" {
		t.Fatalf("poison cost with unit = %#v, want 150 mo", withUnit)
	}
	withoutUnit := quickFacts("poisons", bson.M{"cost": 150})
	if len(withoutUnit) != 1 || withoutUnit[0].Label != "Costo" || withoutUnit[0].Value != "150" {
		t.Fatalf("unlabelled poison cost = %#v, want 150", withoutUnit)
	}
}

func TestRuleSections(t *testing.T) {
	sections := ruleSections(bson.M{"desc": "Apertura.\n\n## Copertura\n\nI gradi non sono cumulativi.\n\n### Esempi\n\nUn muro.\n\n## Copertura\n\n| Tipo | CA |\n| --- | --- |\n| Mezza | +2 |"})
	if len(sections) != 4 || sections[0].ID != "description" || sections[0].Text != "Apertura." ||
		sections[1].Heading != "Copertura" || sections[1].Text != "I gradi non sono cumulativi." ||
		sections[2].Heading != "Esempi" || sections[3].ID == sections[1].ID || !strings.Contains(sections[3].Text, "| Mezza | +2 |") {
		t.Errorf("sections = %#v", sections)
	}
	if got := ruleSections(bson.M{"name": "Combattimento"}); len(got) != 0 {
		t.Errorf("chapter with only links got sections %v", got)
	}
}
