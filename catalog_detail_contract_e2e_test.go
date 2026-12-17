//go:build e2e

package e2e_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	equipmentv1 "github.com/prodzombie/quintaedizione.api/api/proto/equipment/v1"
	"github.com/prodzombie/quintaedizione.api/internal/app"
	"github.com/prodzombie/quintaedizione.api/internal/config"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/dynamicpb"
)

var detailServices = map[string]string{
	"Equipment-Categories": "equipment.v1.EquipmentService.GetEquipmentCategory",
	"Ability-Scores":       "abilities.v1.AbilitiesService.GetAbilityScore",
	"Alignments":           "alignments.v1.AlignmentsService.GetAlignment",
	"Backgrounds":          "backgrounds.v1.BackgroundsService.GetBackground",
	"Classes":              "classes.v1.ClassesService.GetClass",
	"Conditions":           "conditions.v1.ConditionsService.GetCondition",
	"Damage-Types":         "damagetypes.v1.DamageTypesService.GetDamageType",
	"Equipment":            "equipment.v1.EquipmentService.GetEquipment",
	"Feats":                "feats.v1.FeatsService.GetFeat",
	"Languages":            "languages.v1.LanguagesService.GetLanguage",
	"Magic-Items":          "magicitems.v1.MagicItemsService.GetMagicItem",
	"Monsters":             "monsters.v1.MonstersService.GetMonster",
	"Poisons":              "poisons.v1.PoisonsService.GetPoison",
	"Proficiencies":        "proficiencies.v1.ProficienciesService.GetProficiency",
	"Races":                "ancestry.v1.AncestryService.GetRace",
	"Rules":                "rules.v1.RulesService.GetRule",
	"Skills":               "abilities.v1.AbilitiesService.GetSkill",
	"Species":              "ancestry.v1.AncestryService.GetSpecies",
	"Spells":               "spells.v1.SpellsService.GetSpell",
	"Subclasses":           "classes.v1.ClassesService.GetSubclass",
}

func TestImportedDetailContracts(t *testing.T) {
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
		httpApp, err := app.New(&config.Config{Database: config.DatabaseConfig{URI: uri, Name: api.db.Name(), Edition: edition}}, slog.New(slog.NewTextHandler(io.Discard, nil)))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = httpApp.Close() })
		auth, conn := newCatalogGRPCClientForEdition(t, edition)
		md, _ := metadata.FromOutgoingContext(auth)
		for _, lang := range []string{"en", "it"} {
			ctx := metadata.AppendToOutgoingContext(metadata.NewOutgoingContext(t.Context(), md), "accept-language", lang)
			for resource, name := range detailServices {
				t.Run(edition+"/"+lang+"/"+resource, func(t *testing.T) {
					path := filepath.Join("data", "srd", edition, lang, "5e-SRD-"+resource+".json")
					data, err := os.ReadFile(path)
					if os.IsNotExist(err) && ((edition == "5e" && (resource == "Species" || resource == "Poisons")) || (edition == "5.5e" && (resource == "Rules" || resource == "Races"))) {
						return
					}
					if err != nil {
						t.Fatal(err)
					}
					var records []map[string]any
					if err := json.Unmarshal(data, &records); err != nil || len(records) == 0 {
						t.Fatalf("%s: empty or invalid catalog: %v", path, err)
					}
					methodDesc, err := protoregistry.GlobalFiles.FindDescriptorByName(protoreflect.FullName(name))
					if err != nil {
						t.Fatal(err)
					}
					method := methodDesc.(protoreflect.MethodDescriptor)
					for _, record := range records {
						slug := record["index"].(string)
						route := "/v1/" + strings.ToLower(resource) + "/" + slug
						req := dynamicpb.NewMessage(method.Input())
						setString(req, "slug", slug)
						if resource == "Subclasses" {
							parent := record["class"].(map[string]any)["index"].(string)
							setString(req, "class_slug", parent)
							route = "/v1/classes/" + parent + "/subclasses/" + slug
						}
						get := httptest.NewRequest(http.MethodGet, route, nil)
						get.Header.Set("Accept-Language", lang)
						w := httptest.NewRecorder()
						httpApp.Router().ServeHTTP(w, get)
						if w.Code != http.StatusOK {
							t.Fatalf("%s: HTTP %d: %s", slug, w.Code, w.Body)
						}
						resp := dynamicpb.NewMessage(method.Output())
						if err := conn.Invoke(ctx, "/"+string(method.Parent().FullName())+"/"+string(method.Name()), req, resp); err != nil {
							t.Fatalf("%s: %v", slug, err)
						}
						field := method.Output().Fields().Get(0)
						actual := resp.Get(field).Message().Interface()
						expected := dynamicpb.NewMessage(field.Message())
						if err := protojson.Unmarshal(w.Body.Bytes(), expected); err != nil {
							t.Fatalf("%s: HTTP field outside RPC schema: %v", slug, err)
						}
						if !proto.Equal(expected, actual) {
							t.Fatalf("%s: HTTP and gRPC differ", slug)
						}
						var detail map[string]any
						if err := json.Unmarshal(w.Body.Bytes(), &detail); err != nil {
							t.Fatal(err)
						}
						if err := checkSourceDetail(resource, record, detail); err != nil {
							t.Fatalf("%s: %v", slug, err)
						}
						if edition == "5.5e" && resource == "Spells" && slug == "fireball" {
							if size := detailAt(detail, "targeting.area_of_effect.size"); size != float64(20) {
								t.Fatalf("fireball size = %#v, want the original source size 20", size)
							}
							measurement, ok := detailAt(detail, "targeting.area_of_effect.measurement").(map[string]any)
							wantValue, wantUnit := float64(6), "m"
							if lang == "en" {
								wantValue, wantUnit = 20, "ft"
							}
							if !ok || measurement["kind"] != "radius" || measurement["value"] != wantValue || measurement["unit"] != wantUnit {
								t.Fatalf("fireball measurement = %#v, want radius %v %s", measurement, wantValue, wantUnit)
							}
						}
						if edition == "5.5e" && lang == "it" && resource == "Spells" && slug == "acid-splash" {
							measurement, ok := detailAt(detail, "targeting.area_of_effect.measurement").(map[string]any)
							if !ok || measurement["kind"] != "radius" || measurement["value"] != float64(1.5) || measurement["unit"] != "m" {
								t.Fatalf("acid-splash measurement = %#v, want radius 1.5 m", measurement)
							}
						}
						if edition == "5.5e" && lang == "it" && resource == "Spells" && slug == "alarm" {
							if measurement := detailAt(detail, "targeting.area_of_effect.measurement"); measurement != nil {
								t.Fatalf("alarm has no verified measurement, got %#v", measurement)
							}
						}
						if resource == "Proficiencies" {
							subject := record["reference"].(map[string]any)
							if strings.Contains(subject["url"].(string), "/equipment-categories/") {
								checkCategoryLink(t, ctx, httpApp.Router(), conn, lang, detail, subject["index"].(string))
							}
						}
					}
					t.Logf("%d imported records", len(records))
				})
			}
		}
	}
}

func checkCategoryLink(t *testing.T, ctx context.Context, router http.Handler, conn grpc.ClientConnInterface, lang string, detail map[string]any, wantSlug string) {
	t.Helper()
	kind := detailAt(detail, "subject.kind")
	slug := detailAt(detail, "subject.reference.slug")
	if kind != "equipment-categories" || slug != wantSlug {
		t.Fatalf("unexpected proficiency subject %v/%v, want equipment-categories/%s", kind, slug, wantSlug)
	}
	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/v1/%s/%s", kind, slug), nil)
	req.Header.Set("Accept-Language", lang)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	var category equipmentv1.EquipmentCategory
	if err := protojson.Unmarshal(w.Body.Bytes(), &category); err != nil || w.Code != http.StatusOK || category.GetSlug() != wantSlug {
		t.Fatalf("open category %s: HTTP %d: %v", wantSlug, w.Code, err)
	}
	got, err := equipmentv1.NewEquipmentServiceClient(conn).GetEquipmentCategory(ctx, &equipmentv1.GetEquipmentCategoryRequest{Slug: wantSlug})
	if err != nil || !proto.Equal(got.GetCategory(), &category) {
		t.Fatalf("open category %s over gRPC: %v, response matches HTTP: %t", wantSlug, err, proto.Equal(got.GetCategory(), &category))
	}
}

func setString(message *dynamicpb.Message, name protoreflect.Name, value string) {
	message.Set(message.Descriptor().Fields().ByName(name), protoreflect.ValueOfString(value))
}

// requireSourceValue checks ordered source content while allowing the detail service
// to enrich an object with resolved references, progression and other public fields.
func requireSourceValue(path string, source, public any) error {
	switch src := source.(type) {
	case map[string]any:
		if singleton, ok := public.([]any); ok && len(singleton) == 1 {
			public = singleton[0]
		}
		object, ok := public.(map[string]any)
		if !ok {
			return fmt.Errorf("%s: expected object, got %T", path, public)
		}
		if strings.HasPrefix(path, "starting_equipment.options[") && src["option_type"] == "counted_reference" {
			ref, _ := src["of"].(map[string]any)
			url, _ := ref["url"].(string)
			for _, kind := range []string{"equipment-categories", "equipment"} {
				if strings.Contains(url, "/"+kind+"/") && object["of_kind"] != kind {
					return fmt.Errorf("%s: destination kind %v disagrees with %s", path, object["of_kind"], url)
				}
			}
		}
		for k, v := range src {
			if k == "url" {
				continue
			}
			key := k
			if k == "index" {
				key = "slug"
			}
			if k == "desc" {
				if _, exists := object[k]; !exists {
					key = "description"
				}
			}
			if err := requireSourceValue(path+"."+k, v, object[key]); err != nil {
				return err
			}
		}
	case []any:
		entries, ok := public.([]any)
		if !ok || len(src) != len(entries) {
			return fmt.Errorf("%s: expected %d ordered entries, got %T", path, len(src), public)
		}
		for i := range src {
			if err := requireSourceValue(fmt.Sprintf("%s[%d]", path, i), src[i], entries[i]); err != nil {
				return err
			}
		}
	default:
		if paragraphs, ok := public.([]any); ok && len(paragraphs) == 1 {
			public = paragraphs[0]
		}
		if source != public {
			return fmt.Errorf("%s: expected %v, got %v", path, source, public)
		}
	}
	return nil
}

func detailAt(root map[string]any, path string) any {
	var value any = root
	for _, key := range strings.Split(path, ".") {
		object, _ := value.(map[string]any)
		value = object[key]
	}
	return value
}
