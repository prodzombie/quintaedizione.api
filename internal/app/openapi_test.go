package app

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/prodzombie/quintaedizione.api/internal/config"
)

func TestSwaggerServesV1ClassContract(t *testing.T) {
	app := &App{deps: &Dependencies{
		Logger: slog.Default(),
		Config: &config.Config{},
	}}
	app.setupRoutes()

	response := httptest.NewRecorder()
	app.Router().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/swagger", nil))

	if response.Code != http.StatusOK {
		t.Fatalf("GET /swagger returned %d, want 200", response.Code)
	}
	for _, entry := range []string{"openapi: 3.2.1", "- url: /v1", "  /classes:", "operationId: listClasses"} {
		if !strings.Contains(response.Body.String(), entry) {
			t.Errorf("published contract is missing %q", entry)
		}
	}

	t.Run("class detail", func(t *testing.T) {
		var spec struct {
			Paths map[string]struct {
				Get map[string]any
			}
		}
		if err := yaml.Unmarshal(response.Body.Bytes(), &spec); err != nil {
			t.Fatalf("parse published OpenAPI: %v", err)
		}

		operation := spec.Paths["/classes/{class_slug}"].Get
		if operation == nil {
			t.Fatal("published contract is missing GET /classes/{class_slug}")
		}
		wantParameters := []any{map[string]any{
			"name": "class_slug", "in": "path", "required": true,
			"schema": map[string]any{
				"type": "string", "minLength": 1, "maxLength": 50,
				"pattern": "^[A-Za-z0-9_-]+$",
			},
		}}
		if !reflect.DeepEqual(operation["parameters"], wantParameters) {
			t.Errorf("parameters = %v, want %v", operation["parameters"], wantParameters)
		}
		wantSecurity := []any{map[string]any{"ApiKey": []any{}}}
		if !reflect.DeepEqual(operation["security"], wantSecurity) {
			t.Errorf("security = %v, want %v", operation["security"], wantSecurity)
		}

		responses, _ := operation["responses"].(map[string]any)
		for status, schema := range map[string]string{
			"200": "ClassDetail", "400": "Errors", "401": "Errors", "404": "Errors", "500": "Errors",
		} {
			response, _ := responses[status].(map[string]any)
			content, _ := response["content"].(map[string]any)
			jsonBody, _ := content["application/json"].(map[string]any)
			bodySchema, _ := jsonBody["schema"].(map[string]any)
			want := "#/components/schemas/" + schema
			if bodySchema["$ref"] != want {
				t.Errorf("response %s schema = %v, want %q", status, bodySchema, want)
			}
		}
	})
}

func TestClassDetailContractDescribesEventsAndFeatureScales(t *testing.T) {
	app := &App{deps: &Dependencies{Logger: slog.Default(), Config: &config.Config{}}}
	app.setupRoutes()
	response := httptest.NewRecorder()
	app.Router().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/swagger", nil))
	var spec struct {
		Components struct {
			Schemas map[string]map[string]any
		} `yaml:"components"`
	}
	if err := yaml.Unmarshal(response.Body.Bytes(), &spec); err != nil {
		t.Fatalf("parse published OpenAPI: %v", err)
	}
	detail := spec.Components.Schemas["ClassDetail"]
	allOf := detail["allOf"].([]any)
	classDetail := allOf[1].(map[string]any)
	detailProperties := classDetail["properties"].(map[string]any)
	for _, key := range []string{"events", "features"} {
		if _, ok := detailProperties[key]; !ok {
			t.Errorf("ClassDetail is missing %q", key)
		}
	}
	event := spec.Components.Schemas["ClassEvent"]
	if event == nil {
		t.Fatal("OpenAPI is missing ClassEvent")
	}
	eventProperties := event["properties"].(map[string]any)
	if eventProperties["type"].(map[string]any)["enum"] == nil {
		t.Errorf("ClassEvent type schema must enumerate the three event kinds")
	}
	feature := spec.Components.Schemas["FeatureDefinition"]
	if feature == nil {
		t.Fatal("OpenAPI is missing FeatureDefinition")
	}
	featureProperties := feature["properties"].(map[string]any)
	if _, ok := featureProperties["scales"]; !ok {
		t.Error("feature definition schema is missing level-dependent scales")
	}
}

func TestClassDetailContractDocumentsEventStateAndTypedRules(t *testing.T) {
	app := &App{deps: &Dependencies{Logger: slog.Default(), Config: &config.Config{}}}
	app.setupRoutes()
	response := httptest.NewRecorder()
	app.Router().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/swagger", nil))
	var spec struct {
		Components struct {
			Schemas map[string]map[string]any
		} `yaml:"components"`
	}
	if err := yaml.Unmarshal(response.Body.Bytes(), &spec); err != nil {
		t.Fatalf("parse published OpenAPI: %v", err)
	}

	detail := spec.Components.Schemas["ClassDetail"]
	allOf := detail["allOf"].([]any)
	properties := allOf[1].(map[string]any)["properties"].(map[string]any)
	if allOf[0].(map[string]any)["$ref"] != "#/components/schemas/ClassFacts" {
		t.Error("ClassDetail must inherit only class facts that remain on the detail response")
	}
	for _, key := range []string{"events", "features"} {
		if _, ok := properties[key]; !ok {
			t.Errorf("ClassDetail is missing %q", key)
		}
	}
	classSchema := spec.Components.Schemas["Class"]
	classAllOf, ok := classSchema["allOf"].([]any)
	if !ok || len(classAllOf) < 2 {
		t.Fatal("Class must extend shared class facts with list-only source fields")
	}
	classProperties := classAllOf[1].(map[string]any)["properties"].(map[string]any)
	factsProperties := spec.Components.Schemas["ClassFacts"]["properties"].(map[string]any)
	for _, key := range []string{"saving_throws", "proficiencies", "proficiency_choices", "starting_equipment", "starting_equipment_options", "primary_ability", "multi_classing", "spellcasting", "spells"} {
		if _, ok := classProperties[key]; !ok {
			if _, ok := factsProperties[key]; ok {
				continue
			}
			t.Errorf("Class is missing %q", key)
		}
	}
	facts := spec.Components.Schemas["ClassFacts"]
	if facts == nil {
		t.Fatal("OpenAPI is missing ClassFacts")
	}
	factProperties := facts["properties"].(map[string]any)
	for _, key := range []string{"saving_throws", "proficiencies", "proficiency_choices", "starting_equipment", "starting_equipment_options", "multi_classing"} {
		if _, ok := factProperties[key]; ok {
			t.Errorf("ClassFacts includes event-based field %q", key)
		}
	}
}
