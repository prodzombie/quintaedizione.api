//go:build e2e

package e2e_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/prodzombie/quintaedizione.api/internal/app"
	"github.com/prodzombie/quintaedizione.api/internal/config"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
	"github.com/prodzombie/quintaedizione.api/internal/shared"
)

const testEdition = "5.5e"

var api *testAPI

type testAPI struct {
	container testcontainers.Container
	client    *mongo.Client
	db        *mongo.Database
	app       *app.App
	server    *httptest.Server
}

func TestMain(m *testing.M) {
	var err error
	api, err = newTestAPI()
	if err != nil {
		log.Fatalf("failed to setup test API: %v", err)
	}

	code := m.Run()
	api.shutdown()
	os.Exit(code)
}

func newTestAPI() (*testAPI, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	container, err := testcontainers.Run(ctx, "mongo:8.0",
		testcontainers.WithExposedPorts("27017/tcp"),
		testcontainers.WithWaitStrategy(wait.ForListeningPort("27017/tcp")),
	)
	test := &testAPI{container: container}
	ready := false
	defer func() {
		if !ready {
			test.shutdown()
		}
	}()
	if err != nil {
		return nil, fmt.Errorf("start MongoDB container: %w", err)
	}
	endpoint, err := container.Endpoint(ctx, "mongodb")
	if err != nil {
		return nil, fmt.Errorf("get MongoDB endpoint: %w", err)
	}

	cfg := &config.Config{
		Version:  "dev",
		Database: config.DatabaseConfig{URI: endpoint, Name: "classes_e2e", Edition: testEdition},
	}
	test.client, err = platformmongo.Connect(ctx, endpoint)
	if err != nil {
		return nil, err
	}
	test.db = test.client.Database(cfg.Database.Name)
	test.app, err = app.New(cfg, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		return nil, err
	}
	test.server = httptest.NewServer(test.app.Router())
	ready = true
	return test, nil
}

func (a *testAPI) shutdown() {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if a.server != nil {
		a.server.Close()
	}
	if a.app != nil {
		_ = a.app.Close()
	}
	if a.client != nil {
		_ = a.client.Disconnect(ctx)
	}
	if a.container != nil {
		_ = a.container.Terminate(ctx)
	}
}

func (a *testAPI) clearCollections(t *testing.T) {
	t.Helper()
	names, err := a.db.ListCollectionNames(t.Context(), bson.M{})
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range names {
		if _, err := a.db.Collection(name).DeleteMany(t.Context(), bson.M{}); err != nil {
			t.Fatalf("clear %s: %v", name, err)
		}
	}
}

func (a *testAPI) insertDocument(t *testing.T, collection, slug string, data bson.M) {
	t.Helper()
	a.insertLocalizedDocument(t, collection, slug, "en", data)
}

func (a *testAPI) insertLocalizedDocument(t *testing.T, collection, slug, lang string, data bson.M) {
	t.Helper()
	id, err := uuid.NewV7()
	if err != nil {
		t.Fatal(err)
	}
	_, err = a.db.Collection(collection).InsertOne(t.Context(), platformmongo.Envelope[bson.M]{
		ID: id.String(), DocumentKey: platformmongo.DocumentKey{Edition: testEdition, Language: lang, Slug: slug},
		Data: data,
	})
	if err != nil {
		t.Fatalf("insert %s %s: %v", collection, slug, err)
	}
}

func (a *testAPI) insertClass(t *testing.T, id, name string, hitDie int) {
	t.Helper()
	a.insertDocument(t, "classes", id, bson.M{"slug": id, "name": name, "hit_die": hitDie})
}

func (a *testAPI) insertSubclass(t *testing.T, id, name, classID string) {
	t.Helper()
	a.insertDocument(t, "subclasses", id, bson.M{
		"slug": id, "name": name, "description": "Test description for " + name,
		"class": bson.M{"slug": classID},
	})
	key := platformmongo.DocumentKey{Edition: testEdition, Language: "en", Slug: classID}
	_, err := a.db.Collection("classes").UpdateOne(t.Context(), key,
		bson.M{"$push": bson.M{"data.subclasses": bson.M{"slug": id}}})
	if err != nil {
		t.Fatalf("link subclass %s: %v", id, err)
	}
}

// get performs a GET request, asserts the status code, and decodes the
// JSON body into target (if non-nil). It returns the raw response for
// additional assertions.
func (a *testAPI) get(t *testing.T, path string, wantStatus int, target any) *http.Response {
	t.Helper()
	resp, err := http.Get(a.server.URL + path)
	if err != nil {
		t.Fatalf("GET %s: %v", path, err)
	}
	t.Cleanup(func() { resp.Body.Close() })

	if ct := resp.Header.Get("Content-Type"); ct != "application/json" {
		t.Errorf("GET %s: expected Content-Type application/json, got %q", path, ct)
	}
	if resp.StatusCode != wantStatus {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("GET %s: expected status %d, got %d; body: %s", path, wantStatus, resp.StatusCode, body)
	}
	if target != nil {
		if err := json.NewDecoder(resp.Body).Decode(target); err != nil {
			t.Fatalf("GET %s: failed to decode response: %v", path, err)
		}
	}
	return resp
}

func TestE2E_HealthCheck(t *testing.T) {
	var result struct {
		Status   string
		Database struct{ Status string }
	}
	api.get(t, "/health", http.StatusOK, &result)

	if result.Status != "ok" {
		t.Errorf("expected status 'ok', got '%s'", result.Status)
	}
	if result.Database.Status != "healthy" {
		t.Errorf("expected healthy MongoDB, got %q", result.Database.Status)
	}
}

type classPayload struct {
	Slug       string `json:"slug"`
	Name       string `json:"name"`
	HitDie     int    `json:"hit_die"`
	Subclasses []struct {
		Slug string `json:"slug"`
	} `json:"subclasses"`
}

type classPagePayload struct {
	Items      []classPayload `json:"items"`
	NextCursor string         `json:"next_cursor"`
}

func TestE2E_ListClasses(t *testing.T) {
	t.Run("empty list", func(t *testing.T) {
		api.clearCollections(t)

		var result classPagePayload
		api.get(t, "/v1/classes", http.StatusOK, &result)

		if len(result.Items) != 0 {
			t.Fatalf("expected 0 classes, got %d", len(result.Items))
		}
	})

	// Seed data for subsequent subtests.
	api.clearCollections(t)
	api.insertClass(t, "barbarian", "Barbarian", 12)
	api.insertClass(t, "wizard", "Wizard", 6)
	api.insertClass(t, "fighter", "Fighter", 10)

	t.Run("with data", func(t *testing.T) {
		var result classPagePayload
		api.get(t, "/v1/classes", http.StatusOK, &result)

		if len(result.Items) != 3 {
			t.Fatalf("expected 3 classes, got %d", len(result.Items))
		}

	})

	t.Run("with name filter", func(t *testing.T) {
		var result classPagePayload
		api.get(t, "/v1/classes?name=bar", http.StatusOK, &result)

		if len(result.Items) != 1 {
			t.Fatalf("expected 1 classes, got %d", len(result.Items))
		}
		if result.Items[0].Slug != "barbarian" {
			t.Errorf("expected 'barbarian', got '%s'", result.Items[0].Slug)
		}
	})

	t.Run("first cursor page", func(t *testing.T) {
		var result classPagePayload
		api.get(t, "/v1/classes?$limit=2", http.StatusOK, &result)

		if result.NextCursor == "" {
			t.Error("expected next_cursor")
		}
		if len(result.Items) != 2 {
			t.Errorf("expected 2 classes in page, got %d", len(result.Items))
		}
	})

	t.Run("with desc sort", func(t *testing.T) {
		var result classPagePayload
		api.get(t, "/v1/classes?sort=desc", http.StatusOK, &result)

		if result.Items[0].Name != "Wizard" {
			t.Errorf("expected first class 'Wizard' (desc order), got '%s'", result.Items[0].Name)
		}
	})

	t.Run("with source filter", func(t *testing.T) {
		var result classPagePayload
		api.get(t, "/v1/classes?source=DND+2024", http.StatusOK, &result)

		if len(result.Items) != 3 {
			t.Fatalf("expected 3 classes, got %d", len(result.Items))
		}
	})

	t.Run("invalid limit", func(t *testing.T) {
		var result shared.ErrorObject
		api.get(t, "/v1/classes?$limit=-1", http.StatusBadRequest, &result)

		if len(result.Errors) == 0 {
			t.Fatal("expected error response")
		}
		if result.Errors[0].Code != "BAD_REQUEST" {
			t.Errorf("expected code 'BAD_REQUEST', got '%s'", result.Errors[0].Code)
		}
	})

	t.Run("limit exceeds max", func(t *testing.T) {
		var result shared.ErrorObject
		api.get(t, "/v1/classes?$limit=999", http.StatusBadRequest, &result)

		if len(result.Errors) == 0 {
			t.Fatal("expected error response")
		}
	})

	t.Run("invalid offset", func(t *testing.T) {
		var result shared.ErrorObject
		api.get(t, "/v1/classes?$offset=-1", http.StatusBadRequest, &result)

		if len(result.Errors) == 0 {
			t.Fatal("expected error response")
		}
	})

	t.Run("invalid sort", func(t *testing.T) {
		var result shared.ErrorObject
		api.get(t, "/v1/classes?sort=invalid", http.StatusBadRequest, &result)

		if len(result.Errors) == 0 {
			t.Fatal("expected error response")
		}
	})
}

func TestE2E_GetClass(t *testing.T) {
	api.clearCollections(t)
	api.insertClass(t, "barbarian", "Barbarian", 12)
	api.insertSubclass(t, "berserker", "Berserker", "barbarian")
	api.insertSubclass(t, "totem", "Totem", "barbarian")

	t.Run("existing class", func(t *testing.T) {
		var result struct {
			classPayload
			Progression struct{ Subclasses []subclassPayload }
		}
		api.get(t, "/v1/classes/barbarian", http.StatusOK, &result)

		if result.Slug != "barbarian" {
			t.Errorf("expected slug 'barbarian', got '%s'", result.Slug)
		}
		if result.Name != "Barbarian" {
			t.Errorf("expected name 'Barbarian', got '%s'", result.Name)
		}
		if result.HitDie != 12 {
			t.Errorf("expected numeric hit_die 12, got %d", result.HitDie)
		}
		if len(result.Progression.Subclasses) != 2 {
			t.Errorf("expected 2 subclass references, got %d", len(result.Progression.Subclasses))
		}
	})

	t.Run("non-existing class", func(t *testing.T) {
		var result shared.ErrorObject
		api.get(t, "/v1/classes/nonexistent", http.StatusNotFound, &result)

		if len(result.Errors) == 0 {
			t.Fatal("expected error response")
		}
		if result.Errors[0].Code != "NOT_FOUND" {
			t.Errorf("expected code 'NOT_FOUND', got '%s'", result.Errors[0].Code)
		}
	})
}

func TestE2E_ClassDetailEventsResolveFeaturesAndRageScales(t *testing.T) {
	api.clearCollections(t)
	const parent = "barbarian"
	const subclass = "path-of-the-berserker"
	const asi = "barbarian-ability-score-improvement"
	const frenzy = "berserker-frenzy"
	const rage = "barbarian-rage"
	const danger = "barbarian-danger-sense"
	api.insertClass(t, parent, "Barbarian", 12)
	api.insertDocument(t, "subclasses", subclass, bson.M{
		"slug": subclass, "name": "Path of the Berserker", "class": bson.M{"slug": parent},
		"features": bson.A{bson.M{"name": "Frenzy", "description": "Inline duplicate", "level": 3}},
	})
	api.insertDocument(t, "features", asi, bson.M{
		"slug": asi, "name": "Ability Score Improvement", "description": "Canonical improvement text",
		"class": bson.M{"slug": parent},
	})
	api.insertDocument(t, "features", frenzy, bson.M{
		"slug": frenzy, "name": "Frenzy", "description": "Canonical frenzy text",
		"class": bson.M{"slug": parent}, "subclass": bson.M{"slug": subclass},
	})
	api.insertDocument(t, "features", rage, bson.M{
		"slug": rage, "name": "Rage", "description": "Canonical Rage text", "class": bson.M{"slug": parent},
	})
	api.insertDocument(t, "features", danger, bson.M{
		"slug": danger, "name": "Danger Sense", "description": "Canonical Danger Sense text", "class": bson.M{"slug": parent},
	})
	for _, level := range []struct {
		slug    string
		number  int32
		count   int32
		damage  int32
		feature string
	}{
		{"barbarian-1", 1, 2, 2, rage},
		{"barbarian-2", 2, 2, 2, danger},
	} {
		api.insertDocument(t, "levels", level.slug, bson.M{
			"slug": level.slug, "level": level.number, "class": bson.M{"slug": parent},
			"class_specific": bson.M{"rage_count": level.count, "rage_damage_bonus": level.damage},
			"features":       bson.A{bson.M{"slug": level.feature}},
		})
	}
	for _, level := range []struct {
		slug   string
		number int
	}{
		{"barbarian-8", 8}, {"barbarian-4", 4},
	} {
		api.insertDocument(t, "levels", level.slug, bson.M{
			"slug": level.slug, "level": level.number, "class": bson.M{"slug": parent},
			"features": bson.A{bson.M{"slug": asi}},
		})
	}
	api.insertDocument(t, "levels", "berserker-3", bson.M{
		"slug": "berserker-3", "level": 3, "class": bson.M{"slug": parent},
		"subclass": bson.M{"slug": subclass}, "features": bson.A{bson.M{"slug": frenzy}},
	})

	type resourceRecovery struct {
		Rest   string `json:"rest"`
		Amount string `json:"amount"`
	}
	type scale struct {
		ClassLevel  int  `json:"class_level"`
		MaximumUses *int `json:"maximum_uses"`
		Unlimited   bool `json:"unlimited"`
		DamageBonus *int `json:"damage_bonus"`
		CurrentUses *int `json:"current_uses"`
	}
	type feature struct {
		Slug        string `json:"slug"`
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	type featureDefinition struct {
		Slug        string   `json:"slug"`
		Name        string   `json:"name"`
		Description []string `json:"description"`
		Resource    struct {
			Name     string             `json:"name"`
			Recovery []resourceRecovery `json:"recovery"`
		} `json:"resource"`
		Scales []scale `json:"scales"`
	}
	type event struct {
		Type         string `json:"type"`
		Level        int    `json:"level"`
		SubclassSlug string `json:"subclass_slug"`
		Grants       struct {
			FeatureIDs []string `json:"feature_ids"`
		} `json:"grants"`
	}
	var response struct {
		Progression struct {
			Events     []event             `json:"events"`
			Features   []featureDefinition `json:"features"`
			Subclasses []struct {
				Slug           string          `json:"slug"`
				InlineFeatures json.RawMessage `json:"features"`
			} `json:"subclasses"`
		} `json:"progression"`
	}
	api.get(t, "/v1/classes/"+parent, http.StatusOK, &response)
	if len(response.Progression.Features) != 4 {
		t.Fatalf("feature definitions = %+v, want four unique definitions", response.Progression.Features)
	}
	featureBySlug := make(map[string]featureDefinition, len(response.Progression.Features))
	for _, definition := range response.Progression.Features {
		featureBySlug[definition.Slug] = definition
	}
	for _, id := range []string{asi, frenzy, rage, danger} {
		if _, ok := featureBySlug[id]; !ok {
			t.Errorf("feature definitions are missing %q", id)
		}
	}
	rageDef := featureBySlug[rage]
	if !reflect.DeepEqual(rageDef.Description, []string{"Canonical Rage text"}) || rageDef.Resource.Name != "rage" || !reflect.DeepEqual(rageDef.Resource.Recovery, []resourceRecovery{{Rest: "short_rest", Amount: "one"}, {Rest: "long_rest", Amount: "all"}}) {
		t.Errorf("2024 Rage resource = %+v, want canonical text and short/long rest recovery", rageDef)
	}
	var barbarianLevelTwoScale *scale
	for i := range rageDef.Scales {
		if rageDef.Scales[i].ClassLevel == 2 {
			barbarianLevelTwoScale = &rageDef.Scales[i]
		}
	}
	if barbarianLevelTwoScale == nil || barbarianLevelTwoScale.MaximumUses == nil || *barbarianLevelTwoScale.MaximumUses != 2 || barbarianLevelTwoScale.DamageBonus == nil || *barbarianLevelTwoScale.DamageBonus != 2 || barbarianLevelTwoScale.CurrentUses != nil {
		t.Errorf("barbarian-level-2 Rage scale = %+v, want 2 uses, +2 damage, and no tracked current uses", barbarianLevelTwoScale)
	}
	var subclassLevelThree event
	for _, grantEvent := range response.Progression.Events {
		if grantEvent.Level == 3 && grantEvent.SubclassSlug == subclass {
			subclassLevelThree = grantEvent
		}
	}
	if subclassLevelThree.Type != "class_level" || !reflect.DeepEqual(subclassLevelThree.Grants.FeatureIDs, []string{frenzy}) {
		t.Errorf("subclass level event = %+v, want feature %s conditioned on %s", subclassLevelThree, frenzy, subclass)
	}
	if len(response.Progression.Subclasses) != 1 || response.Progression.Subclasses[0].Slug != subclass || response.Progression.Subclasses[0].InlineFeatures != nil {
		t.Errorf("subclass summaries = %+v, want one summary without duplicate inline features", response.Progression.Subclasses)
	}
	levelTwoFound := false
	for _, grantEvent := range response.Progression.Events {
		levelTwoFound = levelTwoFound || (grantEvent.Type == "class_level" && grantEvent.Level == 2 && grantEvent.SubclassSlug == "")
	}
	if !levelTwoFound {
		t.Errorf("events = %+v, missing barbarian class level 2 for a fighter 3 / barbarian 2 build", response.Progression.Events)
	}
}

type subclassPayload struct {
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Class       struct {
		Slug string `json:"slug"`
	} `json:"class"`
}

type subclassListPayload struct {
	Subclasses []subclassPayload `json:"subclasses"`
}

func TestE2E_ListSubclasses(t *testing.T) {
	api.clearCollections(t)
	api.insertClass(t, "barbarian", "Barbarian", 12)
	api.insertSubclass(t, "berserker", "Berserker", "barbarian")
	api.insertSubclass(t, "totem", "Totem", "barbarian")

	t.Run("list subclasses", func(t *testing.T) {
		var result subclassListPayload
		api.get(t, "/v1/classes/barbarian/subclasses", http.StatusOK, &result)

		if len(result.Subclasses) != 2 {
			t.Errorf("expected 2 subclasses, got %d", len(result.Subclasses))
		}
	})

	t.Run("parent not found", func(t *testing.T) {
		var result shared.ErrorObject
		api.get(t, "/v1/classes/nonexistent/subclasses", http.StatusNotFound, &result)

		if len(result.Errors) == 0 {
			t.Fatal("expected error response")
		}
		if result.Errors[0].Code != "NOT_FOUND" {
			t.Errorf("expected code 'NOT_FOUND', got '%s'", result.Errors[0].Code)
		}
	})

	t.Run("with name filter", func(t *testing.T) {
		var result subclassListPayload
		api.get(t, "/v1/classes/barbarian/subclasses?name=ber", http.StatusOK, &result)

		if len(result.Subclasses) != 1 {
			t.Fatalf("expected 1 element, got %d", len(result.Subclasses))
		}
		if result.Subclasses[0].Slug != "berserker" {
			t.Errorf("expected 'berserker', got '%s'", result.Subclasses[0].Slug)
		}
	})
}

func TestE2E_GetSubclass(t *testing.T) {
	api.clearCollections(t)
	api.insertClass(t, "barbarian", "Barbarian", 12)
	api.insertSubclass(t, "berserker", "Berserker", "barbarian")

	t.Run("no recorded levels", func(t *testing.T) {
		var detail struct {
			Progression struct{ Levels json.RawMessage }
		}
		api.get(t, "/v1/classes/barbarian/subclasses/berserker", http.StatusOK, &detail)
		if string(detail.Progression.Levels) != "[]" {
			t.Fatalf("levels = %s, want []", detail.Progression.Levels)
		}
	})

	t.Run("existing subclass", func(t *testing.T) {
		var result struct {
			subclassPayload
			Description []string `json:"description"`
		}
		api.get(t, "/v1/classes/barbarian/subclasses/berserker", http.StatusOK, &result)

		if result.Slug != "berserker" {
			t.Errorf("expected slug 'berserker', got '%s'", result.Slug)
		}
		if result.Name != "Berserker" {
			t.Errorf("expected name 'Berserker', got '%s'", result.Name)
		}
		if result.Class.Slug != "barbarian" {
			t.Errorf("expected class.slug 'barbarian', got %q", result.Class.Slug)
		}
		if !reflect.DeepEqual(result.Description, []string{"Test description for Berserker"}) {
			t.Errorf("unexpected descrizione %q", result.Description)
		}
	})

	t.Run("parent not found", func(t *testing.T) {
		var result shared.ErrorObject
		api.get(t, "/v1/classes/nonexistent/subclasses/berserker", http.StatusNotFound, &result)

		if len(result.Errors) == 0 {
			t.Fatal("expected error response")
		}
		if result.Errors[0].Code != "NOT_FOUND" {
			t.Errorf("expected code 'NOT_FOUND', got '%s'", result.Errors[0].Code)
		}
	})

	t.Run("subclass not found", func(t *testing.T) {
		var result shared.ErrorObject
		api.get(t, "/v1/classes/barbarian/subclasses/nonexistent", http.StatusNotFound, &result)

		if len(result.Errors) == 0 {
			t.Fatal("expected error response")
		}
		if result.Errors[0].Code != "NOT_FOUND" {
			t.Errorf("expected code 'NOT_FOUND', got '%s'", result.Errors[0].Code)
		}
	})
}

func TestE2E_ListClassesCursor(t *testing.T) {
	api.clearCollections(t)
	api.insertClass(t, "barbarian-b", "Barbarian", 12)
	api.insertClass(t, "wizard", "Wizard", 6)
	api.insertClass(t, "barbarian-a", "Barbarian", 12)

	for _, tc := range []struct {
		sort string
		ids  []string
	}{
		{sort: "asc", ids: []string{"barbarian-a", "barbarian-b", "wizard"}},
		{sort: "desc", ids: []string{"wizard", "barbarian-b", "barbarian-a"}},
	} {
		t.Run(tc.sort, func(t *testing.T) {
			request := "/v1/classes?$limit=1&sort=" + tc.sort
			var cursor string
			for i, id := range tc.ids {
				target := request
				if cursor != "" {
					target += "&$after=" + cursor
				}
				var page struct {
					Items      []classPayload  `json:"items"`
					LegacyList json.RawMessage `json:"classi"`
					NextCursor string          `json:"next_cursor"`
				}
				api.get(t, target, http.StatusOK, &page)
				if len(page.Items) != 1 {
					t.Fatalf("page %d: want one class in items, got %d", i+1, len(page.Items))
				}
				if page.LegacyList != nil {
					t.Fatalf("page %d: unexpected classes response field", i+1)
				}
				if page.Items[0].Slug != id {
					t.Fatalf("page %d: got %q, want %q", i+1, page.Items[0].Slug, id)
				}
				cursor = page.NextCursor
				if (cursor != "") != (i < len(tc.ids)-1) {
					t.Fatalf("page %d: unexpected next_cursor %q", i+1, cursor)
				}
			}
		})
	}
}

func TestE2E_SubclassCursor(t *testing.T) {
	api.clearCollections(t)
	api.insertClass(t, "fighter", "Fighter", 10)
	api.insertSubclass(t, "c", "Twin", "fighter")
	api.insertSubclass(t, "a", "First", "fighter")
	api.insertSubclass(t, "b", "Twin", "fighter")
	api.insertSubclass(t, "other", "Other", "wizard")

	const path = "/v1/classes/fighter/subclasses?$limit=2"
	read := func(path string, want ...string) string {
		t.Helper()
		var page map[string]json.RawMessage
		api.get(t, path, http.StatusOK, &page)
		var items []subclassPayload
		if err := json.Unmarshal(page["subclasses"], &items); err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, item := range items {
			got = append(got, item.Slug)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("got subclasses %v, want %v", got, want)
		}
		for _, key := range []string{"page", "number_of_items"} {
			if _, ok := page[key]; ok {
				t.Errorf("unexpected response field %q", key)
			}
		}
		if raw, ok := page["next_cursor"]; ok {
			var cursor string
			if err := json.Unmarshal(raw, &cursor); err != nil || cursor == "" {
				t.Fatalf("invalid next_cursor %s", raw)
			}
			return cursor
		}
		return ""
	}
	cursor := read(path, "a", "b")
	if cursor == "" {
		t.Fatal("missing continuation after first two subclasses")
	}
	if next := read(path+"&$after="+cursor, "c"); next != "" {
		t.Fatalf("unexpected continuation on final page: %q", next)
	}
}
