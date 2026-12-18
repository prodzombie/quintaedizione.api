//go:build e2e

package e2e_test

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	monstersv1 "github.com/prodzombie/quintaedizione.api/api/proto/monsters/v1"
	searchv1 "github.com/prodzombie/quintaedizione.api/api/proto/search/v1"
	spellsv1 "github.com/prodzombie/quintaedizione.api/api/proto/spells/v1"
	"google.golang.org/grpc/metadata"
)

func TestImportedSearchDocumentsMatchCatalogAcrossEditionsAndLanguages(t *testing.T) {
	api.clearCollections(t)
	uri, err := api.container.Endpoint(t.Context(), "mongodb")
	if err != nil {
		t.Fatal(err)
	}
	importer := exec.CommandContext(t.Context(), "go", "run", "./cmd/import-srd")
	importer.Env = append(os.Environ(), "MONGODB_URI="+uri, "MONGODB_DATABASE="+api.db.Name())
	if output, err := importer.CombinedOutput(); err != nil {
		t.Fatalf("import: %v: %s", err, output)
	}
	for _, edition := range []string{"5e", "5.5e"} {
		auth, connection := newCatalogGRPCClientForEdition(t, edition)
		for _, language := range []string{"en", "it"} {
			t.Run(edition+"/"+language, func(t *testing.T) {
				ctx := metadata.AppendToOutgoingContext(auth, "accept-language", language)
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
