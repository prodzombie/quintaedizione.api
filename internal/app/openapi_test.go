package app

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"gopkg.in/yaml.v3"

	"github.com/prodzombie/quintaedizione.api/internal/config"
)

func contractApp(t *testing.T) *App {
	t.Helper()
	client, err := mongo.Connect()
	if err != nil {
		t.Fatal(err)
	}
	app := newApp(client, &config.Config{Database: config.DatabaseConfig{Name: "contract"}, APIKey: "test"}, slog.Default())
	t.Cleanup(func() {
		if err := app.Close(); err != nil {
			t.Error(err)
		}
	})
	return app
}

func TestSwaggerServesV1ClassContract(t *testing.T) {
	app := contractApp(t)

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

func TestSwaggerDescribesSearchContract(t *testing.T) {
	app := contractApp(t)
	response := httptest.NewRecorder()
	app.Router().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/swagger", nil))
	var spec struct {
		Paths map[string]struct {
			Get map[string]any `yaml:"get"`
		} `yaml:"paths"`
		Components struct {
			Schemas map[string]map[string]any `yaml:"schemas"`
		} `yaml:"components"`
	}
	if err := yaml.Unmarshal(response.Body.Bytes(), &spec); err != nil {
		t.Fatalf("parse published OpenAPI: %v", err)
	}
	operation := spec.Paths["/search"].Get
	if operation == nil {
		t.Fatal("published contract is missing GET /search")
	}
	parameters, _ := operation["parameters"].([]any)
	if len(parameters) != 1 {
		t.Fatalf("search parameters = %v, want only q", parameters)
	}
	parameter, _ := parameters[0].(map[string]any)
	schema, _ := parameter["schema"].(map[string]any)
	description, _ := parameter["description"].(string)
	_, hasMinimumLength := schema["minLength"]
	if parameter["name"] != "q" || parameter["required"] == true || hasMinimumLength || !strings.Contains(description, "three Unicode code points") || !strings.Contains(description, "empty items array") {
		t.Errorf("search query parameter = %v, want optional q with descriptive three-code-point eligibility", parameter)
	}
	responses, _ := operation["responses"].(map[string]any)
	response200, _ := responses["200"].(map[string]any)
	if !strings.Contains(response200["description"].(string), "empty items") {
		t.Errorf("200 description = %v, want the successful empty result behavior", response200["description"])
	}
	content, _ := response200["content"].(map[string]any)
	jsonResponse, _ := content["application/json"].(map[string]any)
	bodySchema, _ := jsonResponse["schema"].(map[string]any)
	if bodySchema["$ref"] != "#/components/schemas/SearchResponse" {
		t.Errorf("search response schema = %v, want SearchResponse", bodySchema)
	}
	searchResponse := spec.Components.Schemas["SearchResponse"]
	if searchResponse == nil {
		t.Fatal("OpenAPI is missing SearchResponse schema")
	}
	items := searchResponse["properties"].(map[string]any)["items"].(map[string]any)
	if items["items"].(map[string]any)["$ref"] != "#/components/schemas/SearchResult" {
		t.Errorf("items schema = %v, want SearchResult items", items)
	}
	result := spec.Components.Schemas["SearchResult"]
	if result == nil {
		t.Fatal("OpenAPI is missing SearchResult schema")
	}
	properties := result["properties"].(map[string]any)
	for _, key := range []string{"resource_type", "slug", "class_slug", "name", "excerpt"} {
		if _, ok := properties[key]; !ok {
			t.Errorf("SearchResult is missing %q", key)
		}
	}
}

func TestPublishedDetailRoutesMatchProtectedRouter(t *testing.T) {
	app := contractApp(t)
	response := httptest.NewRecorder()
	app.Router().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/swagger", nil))
	var spec struct {
		Paths map[string]struct {
			Get struct {
				Security []map[string][]string
			}
		}
	}
	if err := yaml.Unmarshal(response.Body.Bytes(), &spec); err != nil {
		t.Fatal(err)
	}
	registered := make(map[string]bool)
	err := chi.Walk(app.router, func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		if method != http.MethodGet || !strings.HasPrefix(route, "/v1/") {
			return nil
		}
		path := strings.TrimSuffix(strings.TrimPrefix(route, "/v1"), "/")
		registered[path] = true
		operation, ok := spec.Paths[path]
		if !ok || !reflect.DeepEqual(operation.Get.Security, []map[string][]string{{"ApiKey": {}}}) {
			t.Errorf("missing secured GET operation for %s", path)
		}
		requestPath := route
		for strings.Contains(requestPath, "{") {
			start := strings.Index(requestPath, "{")
			end := strings.Index(requestPath[start:], "}") + start
			requestPath = requestPath[:start] + "test" + requestPath[end+1:]
		}
		result := httptest.NewRecorder()
		app.Router().ServeHTTP(result, httptest.NewRequest(method, requestPath, nil))
		if result.Code != http.StatusUnauthorized {
			t.Errorf("unauthenticated %s returned %d", route, result.Code)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for path := range spec.Paths {
		if !registered[path] {
			t.Errorf("published path %s has no registered GET route", path)
		}
	}
}

func TestClassDetailContractDescribesEventsAndFeatureScales(t *testing.T) {
	app := contractApp(t)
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
	app := contractApp(t)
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
