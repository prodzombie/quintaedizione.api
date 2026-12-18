//go:build e2e

package e2e_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"reflect"
	"slices"
	"testing"

	"github.com/prodzombie/quintaedizione.api/internal/classes"
	"github.com/prodzombie/quintaedizione.api/internal/classes/inbound"
	"github.com/prodzombie/quintaedizione.api/internal/classes/outbound"
)

func TestImportedClassLevelOneGrants(t *testing.T) {
	uri, err := api.container.Endpoint(t.Context(), "mongodb")
	if err != nil {
		t.Fatal(err)
	}
	db := api.client.Database("level_one_catalog")
	importer := exec.CommandContext(t.Context(), "go", "run", "./cmd/import-srd")
	importer.Env = append(os.Environ(), "MONGODB_URI="+uri, "MONGODB_DATABASE="+db.Name())
	if output, err := importer.CombinedOutput(); err != nil {
		t.Fatalf("import rules catalog: %v\n%s", err, output)
	}

	cases := []struct{ class, feature2014, feature2024 string }{
		{"barbarian", "rage", "barbarian-rage"},
		{"bard", "bardic-inspiration-d6", "bard-bardic-inspiration"},
		{"cleric", "spellcasting-cleric", "cleric-divine-order"},
		{"druid", "spellcasting-druid", "druid-druidic"},
		{"fighter", "fighter-fighting-style", "fighter-fighting-style"},
		{"monk", "monk-unarmored-defense", "monk-martial-arts"},
		{"paladin", "divine-sense", "paladin-lay-on-hands"},
		{"ranger", "favored-enemy-1-type", "ranger-favored-enemy"},
		{"rogue", "sneak-attack", "rogue-sneak-attack"},
		{"sorcerer", "spellcasting-sorcerer", "sorcerer-innate-sorcery"},
		{"warlock", "pact-magic", "warlock-pact-magic"},
		{"wizard", "arcane-recovery", "wizard-arcane-recovery"},
	}
	for _, edition := range []string{"5e", "5.5e"} {
		handler := inbound.NewHandler(classes.NewService(outbound.NewMongoRepository(db, edition), nil)).Routes()
		for _, tc := range cases {
			t.Run(edition+"/"+tc.class, func(t *testing.T) {
				t.Parallel()
				rec := httptest.NewRecorder()
				handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/"+tc.class, nil))
				if rec.Code != http.StatusOK {
					t.Fatalf("class detail: HTTP %d: %s", rec.Code, rec.Body.String())
				}
				var detail struct {
					Progression struct {
						Events []struct {
							Type         string
							Level        int
							Bonus        int `json:"proficiency_bonus"`
							Spellcasting *classes.LevelSpellcasting
							Subclass     string `json:"subclass_slug"`
							Grants       struct {
								Features []string `json:"feature_ids"`
							}
						}
						Features []struct {
							Slug, Name  string
							Description []string
						}
					}
				}
				if err := json.Unmarshal(rec.Body.Bytes(), &detail); err != nil {
					t.Fatal(err)
				}
				assertSelectedClassEventGrants(t, rec.Body.Bytes(), edition, tc.class)
				want := tc.feature2014
				if edition == "5.5e" {
					want = tc.feature2024
				}
				granted := false
				for _, event := range detail.Progression.Events {
					if event.Type == "class_level" && event.Level == 1 && event.Subclass == "" && slices.Contains(event.Grants.Features, want) {
						granted = true
					}
				}
				if !granted {
					t.Fatalf("base class level 1 did not grant %q", want)
				}
				definitions := make(map[string]int, len(detail.Progression.Features))
				for _, feature := range detail.Progression.Features {
					definitions[feature.Slug]++
					if feature.Name == "" || len(feature.Description) == 0 {
						t.Errorf("incomplete feature definition for %q", feature.Slug)
					}
				}
				if definitions[want] != 1 {
					t.Errorf("got %d definitions for granted feature %q, want one", definitions[want], want)
				}

				entryEvents := map[string]int{"starting_class": 0, "multiclass_entry": 0}
				baseLevels := make([]int, 21)
				for _, event := range detail.Progression.Events {
					switch event.Type {
					case "starting_class", "multiclass_entry":
						entryEvents[event.Type]++
					case "class_level":
						if event.Subclass == "" {
							if event.Level < 1 || event.Level > 20 {
								t.Errorf("base class level event has out-of-range level %d", event.Level)
								continue
							}
							baseLevels[event.Level]++
							if want := 2 + (event.Level-1)/4; event.Bonus != want {
								t.Errorf("level %d proficiency bonus %d, want %d", event.Level, event.Bonus, want)
							}
							if tc.class == "wizard" && event.Level == 20 {
								spells := event.Spellcasting
								if spells == nil || !slices.Equal(spells.Slots, []int{4, 3, 3, 3, 3, 2, 2, 1, 1}) || spells.CantripsKnown == nil || *spells.CantripsKnown != 5 {
									t.Errorf("level 20 wizard spellcasting %+v", spells)
								}
							}
						}
					}
					for _, featureID := range event.Grants.Features {
						if definitions[featureID] != 1 {
							t.Errorf("event %s level %d subclass %q references %q with %d definitions; want exactly one",
								event.Type, event.Level, event.Subclass, featureID, definitions[featureID])
						}
					}
				}
				for _, eventType := range []string{"starting_class", "multiclass_entry"} {
					if entryEvents[eventType] != 1 {
						t.Errorf("got %d %s events, want exactly one", entryEvents[eventType], eventType)
					}
				}
				for level := 1; level <= 20; level++ {
					if baseLevels[level] != 1 {
						t.Errorf("base class level %d appears %d times, want exactly once", level, baseLevels[level])
					}
				}
				t.Run("subclass progression", func(t *testing.T) {
					type feature struct {
						Slug, Name  string
						Description []string
					}
					type level struct {
						Level    int
						Features []feature
					}
					byID := make(map[string]feature)
					for _, f := range detail.Progression.Features {
						byID[f.Slug] = f
					}
					want := make(map[string][]level)
					for _, event := range detail.Progression.Events {
						if event.Subclass == "" {
							continue
						}
						row := level{Level: event.Level, Features: []feature{}}
						for _, id := range event.Grants.Features {
							row.Features = append(row.Features, byID[id])
						}
						want[event.Subclass] = append(want[event.Subclass], row)
					}
					if len(want) == 0 {
						t.Fatal("expected subclass grants in the imported catalog")
					}
					for slug, levels := range want {
						rec := httptest.NewRecorder()
						handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/"+tc.class+"/subclasses/"+slug, nil))
						var got struct{ Progression struct{ Levels []level } }
						if rec.Code != http.StatusOK {
							t.Fatalf("%s: HTTP %d", slug, rec.Code)
						}
						if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
							t.Fatal(err)
						}
						if !reflect.DeepEqual(got.Progression.Levels, levels) {
							t.Errorf("%s: subclass levels differ from parent grants (got %d levels, want %d)", slug, len(got.Progression.Levels), len(levels))
						}
					}
				})
			})
		}
	}
}
