//go:build e2e

package e2e_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	monstersv1 "github.com/prodzombie/quintaedizione.api/api/proto/monsters/v1"
	poisonsv1 "github.com/prodzombie/quintaedizione.api/api/proto/poisons/v1"
	searchv1 "github.com/prodzombie/quintaedizione.api/api/proto/search/v1"
	spellsv1 "github.com/prodzombie/quintaedizione.api/api/proto/spells/v1"
	"go.mongodb.org/mongo-driver/v2/bson"
	"google.golang.org/grpc/metadata"
)

func TestImportedSearchDocumentsMatchCatalogAcrossEditionsAndLanguages(t *testing.T) {
	api.clearCollections(t)
	uri, err := api.container.Endpoint(t.Context(), "mongodb")
	if err != nil {
		t.Fatal(err)
	}
	for pass := 1; pass <= 2; pass++ {
		importer := exec.CommandContext(t.Context(), "go", "run", "./cmd/import-srd")
		importer.Env = append(os.Environ(), "MONGODB_URI="+uri, "MONGODB_DATABASE="+api.db.Name())
		if output, err := importer.CombinedOutput(); err != nil {
			t.Fatalf("import %d: %v: %s", pass, err, output)
		}
		// Italian SRD 5.2.1, pp. 225–226. The source labels all 14 prices
		// in mo. The English JSON at 75565106d205 has no unit field.
		for language, unit := range map[string]any{"it": "mo", "en": bson.M{"$exists": false}} {
			filter := bson.M{"edition": "5.5e", "language": language, "data.cost_unit": unit}
			if count, err := api.db.Collection("poisons").CountDocuments(t.Context(), filter); err != nil || count != 14 {
				t.Fatalf("import %d: %s poison price units count=%d, error=%v", pass, language, count, err)
			}
		}
	}
	for _, edition := range []string{"5e", "5.5e"} {
		for _, language := range []string{"en", "it"} {
			t.Run(edition+"/"+language, func(t *testing.T) {
				auth, connection := newCatalogGRPCClientForEdition(t, edition)
				md, ok := metadata.FromOutgoingContext(auth)
				if !ok {
					t.Fatal("gRPC client context omitted API key metadata")
				}
				ctx, cancel := context.WithTimeout(metadata.NewOutgoingContext(t.Context(), md.Copy()), 2*time.Minute)
				defer cancel()
				ctx = metadata.AppendToOutgoingContext(ctx, "accept-language", language)
				client := searchv1.NewSearchServiceClient(connection)
				want := sourceIdentities(t, edition, language)
				got := map[string]*searchv1.SearchDocument{}
				token := ""
				for {
					page, err := client.ListSearchDocuments(ctx, &searchv1.ListSearchDocumentsRequest{PageSize: 100, PageToken: token})
					if err != nil {
						t.Fatal(err)
					}
					if page.GetRevision() == "" {
						t.Fatal("page omitted catalog revision")
					}
					for _, item := range page.GetItems() {
						key := documentIdentity(item.GetResourceType(), item.GetSlug(), item.GetClassSlug())
						if _, exists := got[key]; exists {
							t.Fatalf("duplicate document %s", key)
						}
						got[key] = item
						sectionIDs := map[string]bool{}
						for _, section := range item.GetSections() {
							if section.GetSectionId() == "" || sectionIDs[section.GetSectionId()] {
								t.Errorf("%s has empty or duplicate section ID %q", key, section.GetSectionId())
							}
							sectionIDs[section.GetSectionId()] = true
						}
					}
					if page.GetNextPageToken() == "" {
						break
					}
					token = page.GetNextPageToken()
				}
				if len(got) != len(want) {
					t.Fatalf("API listed %d documents, source contains %d", len(got), len(want))
				}
				for key, expectedName := range want {
					if got[key] == nil {
						t.Errorf("API omitted source identity %s", key)
					} else if got[key].GetName() != expectedName {
						t.Errorf("title for %s = %q, want %q", key, got[key].GetName(), expectedName)
					}
				}
				verifyImportedReferenceFacts(t, got, edition, language)
				if edition == "5.5e" {
					unit := ""
					if language == "it" {
						unit = "mo"
					}
					poisons := poisonsv1.NewPoisonsServiceClient(connection)
					for _, entry := range got {
						if entry.GetResourceType() != "poisons" {
							continue
						}
						detail, err := poisons.GetPoison(ctx, &poisonsv1.GetPoisonRequest{Slug: entry.GetSlug()})
						if err != nil || detail.GetPoison().GetCostUnit() != unit {
							t.Fatalf("poison %s: detail=%v, error=%v", entry.GetSlug(), detail, err)
						}
						cost := fmt.Sprint(detail.GetPoison().GetCost())
						assertSearchFact(t, entry, "Costo", strings.TrimSpace(cost+" "+unit))
					}
				}
				aliasCount := 0
				if language == "it" {
					english := sourceIdentities(t, edition, "en")
					aliases := 0
					matchedPairs := 0
					for key, entry := range got {
						expected, ok := english[key]
						if ok {
							matchedPairs++
							if entry.GetEnglishName() != expected {
								t.Errorf("alias %s = %q, want %q", key, entry.GetEnglishName(), expected)
							}
							aliases++
						} else if entry.GetEnglishName() != "" {
							t.Errorf("unmatched alias on %s: %q", key, entry.GetEnglishName())
						}
					}
					if aliases != matchedPairs || aliases != len(want) {
						t.Fatalf("matched %d aliases; expected %d matching English identities and %d Italian documents", aliases, matchedPairs, len(want))
					}
					aliasCount = aliases
				}
				if edition == "5.5e" && language == "it" {
					fireball := got[documentIdentity("spells", "fireball", "")]
					if fireball == nil || fireball.GetName() != "Palla di fuoco" || fireball.SpellLevel == nil || fireball.GetSpellLevel() != 3 || fireball.GetSpellRange() != "45 metri" || fireball.GetSpellCastingTime() != "azione" {
						t.Fatalf("fireball summary = %v", fireball)
					}
					spellDetail, err := spellsv1.NewSpellsServiceClient(connection).GetSpell(ctx, &spellsv1.GetSpellRequest{Slug: "fireball"})
					if err != nil || spellDetail.GetSpell().GetLevel() != fireball.GetSpellLevel() || spellDetail.GetSpell().GetTargeting().GetRange() != fireball.GetSpellRange() || spellDetail.GetSpell().GetCasting().GetTime() != fireball.GetSpellCastingTime() {
						t.Fatalf("fireball summary/detail differ: %v / %v / %v", fireball, spellDetail, err)
					}
					goblin := got[documentIdentity("monsters", "goblin-warrior", "")]
					if goblin == nil || goblin.GetName() != "Goblin guerriero" || goblin.MonsterArmorClass == nil || goblin.GetMonsterArmorClass() != 15 || goblin.MonsterHitPoints == nil || goblin.GetMonsterHitPoints() != 10 || goblin.MonsterChallengeRating == nil || goblin.GetMonsterChallengeRating() != 0.25 {
						t.Fatalf("goblin summary = %v", goblin)
					}
					monsterDetail, err := monstersv1.NewMonstersServiceClient(connection).GetMonster(ctx, &monstersv1.GetMonsterRequest{Slug: "goblin-warrior"})
					if err != nil || monsterDetail.GetMonster().GetChallengeRating() != goblin.GetMonsterChallengeRating() || monsterDetail.GetMonster().GetHitPoints().GetValue() != goblin.GetMonsterHitPoints() || len(monsterDetail.GetMonster().GetArmorClass()) == 0 || monsterDetail.GetMonster().GetArmorClass()[0].GetValue() != goblin.GetMonsterArmorClass() {
						t.Fatalf("goblin summary/detail differ: %v / %v / %v", goblin, monsterDetail, err)
					}
					bonus := false
					for _, section := range goblin.GetSections() {
						if section.GetSectionId() == "bonus-actions/fuga-agile" && section.GetText() == "Il goblin effettua l'azione di Disimpegno o Nascondersi." {
							bonus = true
						}
					}
					if !bonus {
						t.Fatal("Goblin guerriero lacks Fuga agile bonus action section")
					}
					barbarian := got[documentIdentity("classes", "barbarian", "")]
					ira := false
					if barbarian != nil {
						for _, section := range barbarian.GetSections() {
							if section.GetSectionId() == "features/barbarian-rage" {
								ira = true
							}
						}
					}
					if !ira {
						t.Fatal("Barbaro lacks Ira level feature")
					}
					if got[documentIdentity("equipment-categories", "adventuring-gear", "")] == nil {
						t.Fatal("equipment category missing")
					}
					t.Logf("verified %d source identities, all %d English pairs, and list/detail facts", len(want), aliasCount)
				}
				if edition == "5.5e" && language == "it" {
					legacy, err := client.Search(ctx, &searchv1.SearchRequest{Query: "uoc"})
					if err != nil {
						t.Fatalf("legacy Search: %v", err)
					}
					if len(legacy.GetItems()) == 0 {
						t.Fatal("legacy Search behavior returned no fireball matches")
					}
				}
			})
		}
	}
}

func verifyImportedReferenceFacts(t *testing.T, got map[string]*searchv1.SearchDocument, edition, language string) {
	t.Helper()
	ability := importedSourceRecord(t, edition, language, "Ability-Scores", "str")
	assertSearchFact(t, got[documentIdentity("ability-scores", "str", "")], "Caratteristica", ability["full_name"])

	skill := importedSourceRecord(t, edition, language, "Skills", "acrobatics")
	abilityRef, _ := skill["ability_score"].(map[string]any)
	assertSearchFact(t, got[documentIdentity("skills", "acrobatics", "")], "Caratteristica", abilityRef["name"])

	if edition == "5e" {
		alignment := importedSourceRecord(t, edition, language, "Alignments", "lawful-good")
		assertSearchFact(t, got[documentIdentity("alignments", "lawful-good", "")], "Sigla", alignment["abbreviation"])

		ancestry := importedSourceRecord(t, edition, language, "Races", "dwarf")
		for _, field := range []struct{ key, id, heading string }{
			{"age", "age", "Età"}, {"alignment", "alignment", "Allineamento"},
			{"language_desc", "language-description", "Lingue"}, {"size_description", "size-description", "Taglia"},
		} {
			assertSearchSection(t, got[documentIdentity("races", "dwarf", "")], field.id, field.heading, ancestry[field.key])
		}
		lance := importedSourceRecord(t, edition, language, "Equipment", "lance")
		assertSearchSection(t, got[documentIdentity("equipment", "lance", "")], "special", "Speciale", lance["special"])
		background := importedSourceRecord(t, edition, language, "Backgrounds", "acolyte")
		feature, _ := background["feature"].(map[string]any)
		featureName, _ := feature["name"].(string)
		assertSearchSection(t, got[documentIdentity("backgrounds", "acolyte", "")], "feature/"+testSectionSlug(featureName), featureName, feature["desc"])
	}

	if edition == "5.5e" {
		background := importedSourceRecord(t, edition, language, "Backgrounds", "acolyte")
		feat, _ := background["feat"].(map[string]any)
		assertSearchFact(t, got[documentIdentity("backgrounds", "acolyte", "")], "Talento", feat["name"])
		featName, _ := feat["name"].(string)
		assertSearchSection(t, got[documentIdentity("backgrounds", "acolyte", "")], "feat/"+testSectionSlug(featName), featName, feat["note"])

		origin := importedSourceRecord(t, edition, language, "Feats", "alert")
		assertSearchFact(t, got[documentIdentity("feats", "alert", "")], "Tipo", origin["type"])

		common := importedSourceRecord(t, edition, language, "Languages", "common")
		assertSearchFact(t, got[documentIdentity("languages", "common", "")], "Rara", rarityText(t, common["is_rare"]))
		abyssal := importedSourceRecord(t, edition, language, "Languages", "abyssal")
		assertSearchFact(t, got[documentIdentity("languages", "abyssal", "")], "Rara", rarityText(t, abyssal["is_rare"]))

		lance := importedSourceRecord(t, edition, language, "Equipment", "lance")
		assertSearchSection(t, got[documentIdentity("equipment", "lance", "")], "notes", "Note", lance["notes"])
	}
}

func assertSearchFact(t *testing.T, item *searchv1.SearchDocument, label string, expected any) {
	t.Helper()
	if item == nil {
		t.Fatalf("missing search document for fact %s=%v", label, expected)
	}
	want := fmt.Sprint(expected)
	for _, fact := range item.GetQuickFacts() {
		if fact.GetLabel() == label && fact.GetValue() == want {
			return
		}
	}
	t.Errorf("%s facts = %v; want %s=%q", item.GetSlug(), item.GetQuickFacts(), label, want)
}

func assertSearchSection(t *testing.T, item *searchv1.SearchDocument, id, heading string, expected any) {
	t.Helper()
	if item == nil {
		t.Fatalf("missing search document for section %s", id)
	}
	want := sourceText(expected)
	for _, section := range item.GetSections() {
		if section.GetSectionId() == id {
			if section.GetHeading() != heading || section.GetText() != want {
				t.Errorf("section %s = (%q, %q); want (%q, %q)", id, section.GetHeading(), section.GetText(), heading, want)
			}
			return
		}
	}
	t.Errorf("%s missing section %s", item.GetSlug(), id)
}

func sourceText(value any) string {
	switch text := value.(type) {
	case string:
		return text
	case []any:
		var parts []string
		for _, item := range text {
			if s, ok := item.(string); ok {
				parts = append(parts, s)
			}
		}
		return strings.TrimSpace(strings.Join(parts, "\n"))
	default:
		return ""
	}
}

func testSectionSlug(value any) string {
	text, _ := value.(string)
	return strings.ReplaceAll(strings.ToLower(strings.TrimSpace(text)), " ", "-")
}

func rarityText(t *testing.T, value any) string {
	t.Helper()
	rare, ok := value.(bool)
	if !ok {
		t.Fatalf("source is_rare = %v; want a boolean", value)
	}
	if rare {
		return "Sì"
	}
	return "No"
}

func importedSourceRecord(t *testing.T, edition, language, resource, slug string) map[string]any {
	t.Helper()
	path := filepath.Join("data", "srd", edition, language, "5e-SRD-"+resource+".json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read source record %s: %v", path, err)
	}
	var records []map[string]any
	if err := json.Unmarshal(data, &records); err != nil {
		t.Fatalf("decode source records %s: %v", path, err)
	}
	for _, record := range records {
		if record["index"] == slug {
			return record
		}
	}
	t.Fatalf("source record %s/%s/%s not found", edition, resource, slug)
	return nil
}

func sourceIdentities(t *testing.T, edition, language string) map[string]string {
	t.Helper()
	out := make(map[string]string)
	for resource := range detailServices {
		path := filepath.Join("data", "srd", edition, language, "5e-SRD-"+resource+".json")
		data, err := os.ReadFile(path)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		var records []map[string]any
		if err := json.Unmarshal(data, &records); err != nil {
			t.Fatalf("decode %s: %v", path, err)
		}
		kind := strings.ToLower(resource)
		if resource == "Equipment-Categories" {
			kind = "equipment-categories"
		}
		for _, record := range records {
			slug, _ := record["index"].(string)
			if slug == "" {
				continue
			}
			parent := ""
			if resource == "Subclasses" {
				class, _ := record["class"].(map[string]any)
				parent, _ = class["index"].(string)
			}
			name, _ := record["name"].(string)
			out[documentIdentity(kind, slug, parent)] = name
		}
	}
	return out
}

func documentIdentity(kind, slug, parent string) string {
	return fmt.Sprintf("%s/%s/%s", kind, slug, parent)
}
