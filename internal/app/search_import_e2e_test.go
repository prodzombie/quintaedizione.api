//go:build e2e

package app

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/prodzombie/quintaedizione.api/internal/config"
	searchquery "github.com/prodzombie/quintaedizione.api/internal/search"
	searchout "github.com/prodzombie/quintaedizione.api/internal/search/outbound"
	"github.com/prodzombie/quintaedizione.api/internal/testutil/sliceacceptance"
)

func TestImportedEntriesResolveThroughDetailRoutes(t *testing.T) {
	client := sliceacceptance.Connect(t)
	db := client.Database("search_import_test_" + uuid.NewString())
	t.Cleanup(func() { _ = db.Drop(t.Context()) })

	type fixture struct {
		collection string
		slug       string
		name       string
		path       string
		parentSlug string
		edition    string
		language   string
		data       bson.M
	}
	fixtures := []fixture{{
		collection: "backgrounds", slug: "fire-acolyte", name: "Acolyte", path: "/v1/backgrounds/fire-acolyte",
		data: bson.M{
			"slug": "fire-acolyte", "name": "Acolyte",
			"feature": bson.M{"name": "Fire Adept", "desc": bson.A{"The adept commands fuoco."}},
		},
	}, {
		collection: "alignments", slug: "chaotic-good", name: "Chaotic Good", path: "/v1/alignments/chaotic-good",
		data: bson.M{"slug": "chaotic-good", "name": "Chaotic Good", "abbreviation": "CG", "desc": "Difende chi fugge dal fuoco."},
	}, {
		collection: "conditions", slug: "burning", name: "Burning", path: "/v1/conditions/burning",
		data: bson.M{"slug": "burning", "name": "Burning", "desc": bson.A{"Il bersaglio è avvolto dal fuoco."}, "description": "Il bersaglio è avvolto dal fuoco."},
	}, {
		collection: "damage-types", slug: "fire", name: "Fire", path: "/v1/damage-types/fire",
		data: bson.M{"slug": "fire", "name": "Fire", "desc": bson.A{"Il fuoco brucia la creatura."}, "description": "Il fuoco brucia la creatura."},
	}, {
		collection: "equipment", slug: "fire-torch", name: "Torch", path: "/v1/equipment/fire-torch",
		data: bson.M{"slug": "fire-torch", "name": "Torch", "desc": "La torcia illumina il fuoco."},
	}, {
		collection: "feats", slug: "fire-affinity", name: "Fire Affinity", path: "/v1/feats/fire-affinity",
		data: bson.M{"slug": "fire-affinity", "name": "Fire Affinity", "description": "La creatura resiste al fuoco."},
	}, {
		collection: "languages", slug: "ignian", name: "Ignian", path: "/v1/languages/ignian",
		data: bson.M{"slug": "ignian", "name": "Ignian", "desc": "Parlato dagli spiriti del fuoco."},
	}, {
		collection: "magic-items", slug: "ember-ring", name: "Ember Ring", path: "/v1/magic-items/ember-ring",
		data: bson.M{"slug": "ember-ring", "name": "Ember Ring", "desc": bson.A{"L'anello conserva il calore del fuoco."}},
	}, {
		collection: "monsters", slug: "flame-beast", name: "Flame Beast", path: "/v1/monsters/flame-beast",
		data: bson.M{"slug": "flame-beast", "name": "Flame Beast", "description": "La bestia è nata dal fuoco."},
	}, {
		collection: "poisons", slug: "ember-venom", name: "Ember Venom", path: "/v1/poisons/ember-venom",
		data: bson.M{"slug": "ember-venom", "name": "Ember Venom", "type": "injury", "cost": 25, "description": "Tossina preparata con cenere di fuoco."},
	}, {
		collection: "proficiencies", slug: "fire-lore", name: "Fire Lore", path: "/v1/proficiencies/fire-lore",
		data: bson.M{"slug": "fire-lore", "name": "Fire Lore", "type": "skill", "classes": bson.A{}, "desc": "Conoscenza delle creature di fuoco."},
	}, {
		collection: "rules", slug: "fire-rules", name: "Fire Rules", path: "/v1/rules/fire-rules",
		data: bson.M{"slug": "fire-rules", "name": "Fire Rules", "desc": "Regole per le zone invase dal fuoco."},
	}, {
		collection: "classes", slug: "fire-mage", name: "Fire Mage", path: "/v1/classes/fire-mage",
		data: bson.M{"slug": "fire-mage", "name": "Fire Mage", "hit_die": 8, "desc": bson.A{"Studia le arti del fuoco."}},
	}, {
		collection: "subclasses", slug: "path-of-fire", name: "Path of Fire", parentSlug: "fire-mage",
		path: "/v1/classes/fire-mage/subclasses/path-of-fire",
		data: bson.M{"slug": "path-of-fire", "name": "Path of Fire", "subclass_flavor": "Primal Path", "class": bson.M{"slug": "fire-mage", "name": "Fire Mage"}, "desc": bson.A{"Incendia i nemici con fuoco."}},
	}, {
		collection: "species", slug: "emberkin", name: "Emberkin", path: "/v1/species/emberkin",
		data: bson.M{"slug": "emberkin", "name": "Emberkin", "speed": 30, "desc": "Nato dalle ceneri del fuoco."},
	}, {
		collection: "races", slug: "fireborn", name: "Fireborn", path: "/v1/races/fireborn", edition: "5e", language: "en",
		data: bson.M{"slug": "fireborn", "name": "Fireborn", "speed": 30, "desc": "Forged in the heart of fuoco."},
	}, {
		collection: "ability-scores", slug: "fire-sense", name: "Fire Sense", path: "/v1/ability-scores/fire-sense",
		data: bson.M{"slug": "fire-sense", "name": "Fire Sense", "description": "A keen sense for fuoco."},
	}, {
		collection: "skills", slug: "fire-lore-skill", name: "Fire Lore", path: "/v1/skills/fire-lore-skill",
		data:     bson.M{"slug": "fire-lore-skill", "name": "Fire Lore", "description": "Knowledge of fuoco and its creatures."},
		language: "en",
	}, {
		collection: "spells", slug: "palla-di-fuoco", name: "Palla di fuoco", path: "/v1/spells/palla-di-fuoco",
		data: bson.M{"slug": "palla-di-fuoco", "name": "Palla di fuoco", "desc": "Scaglia una sfera di fuoco."},
	}}
	for _, fixture := range fixtures {
		edition, language := fixture.edition, fixture.language
		if edition == "" {
			edition = "5.5e"
		}
		if language == "" {
			language = "it"
		}
		_, err := db.Collection(fixture.collection).InsertOne(t.Context(), bson.M{
			"_id": uuid.NewString(), "edition": edition, "language": language, "slug": fixture.slug, "data": fixture.data,
		})
		if err != nil {
			t.Fatal(err)
		}
	}

	routers := make(map[string]http.Handler)
	for _, fixture := range fixtures {
		edition := fixture.edition
		if edition == "" {
			edition = "5.5e"
		}
		if _, ok := routers[edition]; !ok {
			cfg := &config.Config{Database: config.DatabaseConfig{Name: db.Name(), Edition: edition}}
			routers[edition] = newApp(client, cfg, slog.Default()).Router()
		}
	}

	for _, fixture := range fixtures {
		edition, language := fixture.edition, fixture.language
		if edition == "" {
			edition = "5.5e"
		}
		if language == "" {
			language = "it"
		}
		entries, err := searchout.NewMongoRepository(db).Load(t.Context(), edition, language)
		if err != nil {
			t.Errorf("load imported catalog for %s/%s: %v", edition, language, err)
			continue
		}
		results := searchquery.NewForEdition(entries, language, edition).Find("uoc")
		searchRequest := httptest.NewRequest(http.MethodGet, "/v1/search?q=uoc", nil)
		searchRequest.Header.Set("Accept-Language", language)
		searchResponse := httptest.NewRecorder()
		routers[edition].ServeHTTP(searchResponse, searchRequest)
		if searchResponse.Code != http.StatusOK {
			t.Errorf("search GET returned %d, want 200: %s", searchResponse.Code, searchResponse.Body.String())
		} else {
			vary := strings.Join(searchResponse.Header().Values("Vary"), ",")
			if !strings.Contains(strings.ToLower(vary), "accept-language") {
				t.Errorf("search Vary = %q, want Accept-Language", vary)
			}
			var body struct {
				Items []struct {
					Type      string `json:"resource_type"`
					Slug      string `json:"slug"`
					ClassSlug string `json:"class_slug"`
					Name      string `json:"name"`
					Excerpt   []struct {
						Text  string `json:"text"`
						Match bool   `json:"match"`
					} `json:"excerpt"`
				} `json:"items"`
			}
			if err := json.Unmarshal(searchResponse.Body.Bytes(), &body); err != nil {
				t.Errorf("decode search response: %v", err)
			} else if len(body.Items) != len(results) {
				t.Errorf("HTTP search returned %d items, query returned %d", len(body.Items), len(results))
			} else {
				for i, item := range body.Items {
					want := results[i]
					if item.Type != want.Type || item.Slug != want.ID || item.ClassSlug != want.ClassSlug || item.Name != want.Name {
						t.Errorf("HTTP item %d = %+v, want %+v", i, item, want)
						continue
					}
					if len(item.Excerpt) != len(want.Excerpt) {
						t.Errorf("HTTP excerpt for %s has %d segments, want %d", item.Slug, len(item.Excerpt), len(want.Excerpt))
						continue
					}
					for j, segment := range item.Excerpt {
						if segment.Text != want.Excerpt[j].Text || segment.Match != want.Excerpt[j].Match {
							t.Errorf("HTTP excerpt segment for %s = %+v, want %+v", item.Slug, segment, want.Excerpt[j])
						}
					}
				}
			}
		}
		found := false
		for _, result := range results {
			if result.Type == fixture.collection && result.ID == fixture.slug && result.Name == fixture.name && result.ClassSlug == fixture.parentSlug {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("search results %#v do not contain %s/%s", results, fixture.collection, fixture.slug)
			continue
		}
		request := httptest.NewRequest(http.MethodGet, fixture.path, nil)
		request.Header.Set("Accept-Language", language)
		response := httptest.NewRecorder()
		routers[edition].ServeHTTP(response, request)
		if response.Code != http.StatusOK {
			t.Errorf("detail GET %s returned %d, want 200: %s", fixture.path, response.Code, response.Body.String())
		}
	}
	request := httptest.NewRequest(http.MethodGet, "/v1/search?q=absent-fragment", nil)
	request.Header.Set("Accept-Language", "it")
	response := httptest.NewRecorder()
	routers["5.5e"].ServeHTTP(response, request)
	var empty struct {
		Items []json.RawMessage `json:"items"`
	}
	if response.Code != http.StatusOK || json.Unmarshal(response.Body.Bytes(), &empty) != nil || empty.Items == nil || len(empty.Items) != 0 {
		t.Fatalf("empty search response = %d %s, want HTTP 200 and an empty items array", response.Code, response.Body.String())
	}
}
