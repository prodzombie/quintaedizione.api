package inbound

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/prodzombie/quintaedizione.api/internal/classes"
	"github.com/prodzombie/quintaedizione.api/internal/shared"
)

type mockService struct {
	listClassesFunc    func(ctx context.Context, filter classes.ClassesListFilter) ([]classes.Class, bool, error)
	getClassFunc       func(ctx context.Context, id, language string) (*classes.Class, error)
	listSubclassesFunc func(ctx context.Context, classID string, filter shared.CursorListFilter) ([]classes.Subclass, bool, error)
	getSubclassFunc    func(ctx context.Context, classID, subclassID string) (*classes.Subclass, error)
}

func (m *mockService) ListClasses(ctx context.Context, filter classes.ClassesListFilter) ([]classes.Class, bool, error) {
	if m.listClassesFunc != nil {
		return m.listClassesFunc(ctx, filter)
	}
	return nil, false, nil
}

func (m *mockService) GetClassDetail(ctx context.Context, id, language string) (*classes.Class, error) {
	if m.getClassFunc != nil {
		return m.getClassFunc(ctx, id, language)
	}
	return nil, nil
}

func (m *mockService) ListSubclasses(ctx context.Context, classID string, filter shared.CursorListFilter) ([]classes.Subclass, bool, error) {
	if m.listSubclassesFunc != nil {
		return m.listSubclassesFunc(ctx, classID, filter)
	}
	return nil, false, nil
}

func (m *mockService) GetSubclass(ctx context.Context, classID, subclassID string) (*classes.Subclass, error) {
	if m.getSubclassFunc != nil {
		return m.getSubclassFunc(ctx, classID, subclassID)
	}
	return nil, nil
}

func TestHandler_ListClasses(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc := &mockService{
			listClassesFunc: func(_ context.Context, _ classes.ClassesListFilter) ([]classes.Class, bool, error) {
				return []classes.Class{
					{Slug: "barbarian", Name: "Barbarian", HitDie: 12},
					{Slug: "wizard", Name: "Wizard", HitDie: 6},
				}, false, nil
			},
		}

		handler := NewHandler(svc)
		r := chi.NewRouter()
		r.Mount("/classes", handler.Routes())

		req := httptest.NewRequest(http.MethodGet, "/classes", nil)
		rec := httptest.NewRecorder()

		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", rec.Code)
		}

		var response classListResponse
		if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
			t.Fatalf("failed to decode response: %v", err)
		}

		if len(response.Items) != 2 {
			t.Errorf("expected 2 classes, got %d", len(response.Items))
		}
	})

	t.Run("with query params", func(t *testing.T) {
		var capturedFilter classes.ClassesListFilter

		svc := &mockService{
			listClassesFunc: func(_ context.Context, filter classes.ClassesListFilter) ([]classes.Class, bool, error) {
				capturedFilter = filter
				return nil, false, nil
			},
		}

		handler := NewHandler(svc)
		r := chi.NewRouter()
		r.Mount("/classes", handler.Routes())

		req := httptest.NewRequest(http.MethodGet, "/classes?name=bar&$limit=10&sort=desc", nil)
		rec := httptest.NewRecorder()

		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", rec.Code)
		}

		if capturedFilter.Name == nil || *capturedFilter.Name != "bar" {
			t.Errorf("expected name filter 'bar', got %v", capturedFilter.Name)
		}
		if capturedFilter.Limit != 10 {
			t.Errorf("expected limit 10, got %d", capturedFilter.Limit)
		}
		if capturedFilter.Sort != shared.SortDesc {
			t.Errorf("expected sort desc, got %s", capturedFilter.Sort)
		}
	})

	t.Run("service error", func(t *testing.T) {
		svc := &mockService{
			listClassesFunc: func(_ context.Context, _ classes.ClassesListFilter) ([]classes.Class, bool, error) {
				return nil, false, shared.NewInternalError(nil)
			},
		}

		handler := NewHandler(svc)
		r := chi.NewRouter()
		r.Mount("/classes", handler.Routes())

		req := httptest.NewRequest(http.MethodGet, "/classes", nil)
		rec := httptest.NewRecorder()

		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusInternalServerError {
			t.Errorf("expected status 500, got %d", rec.Code)
		}
	})
}

func TestHandler_GetClass(t *testing.T) {
	t.Run("multiclass eligibility is authoritative on entry event", func(t *testing.T) {
		options := []classes.Option{
			{AbilityScore: &classes.Reference{Slug: "str", Name: "STR"}, MinimumScore: 13},
			{AbilityScore: &classes.Reference{Slug: "dex", Name: "DEX"}, MinimumScore: 13},
		}
		multiclassing := &classes.MultiClassing{
			PrerequisiteOptions: &classes.Choice{Choose: 1, From: classes.OptionSet{Options: &options}},
		}
		class := classes.Class{
			ClassFields: classes.ClassFields{MultiClassing: multiclassing},
			Events: []classes.ClassEvent{
				{Type: classes.StartingClassEvent},
				{Type: classes.MulticlassEntryEvent, Eligibility: &classes.ClassEligibility{
					Prerequisites:       []classes.MultiClassPrerequisite{},
					PrerequisiteOptions: multiclassing.PrerequisiteOptions,
				}},
			},
			Progression: &classes.Progression{},
		}
		body, err := json.Marshal(classDetail(class))
		if err != nil {
			t.Fatalf("encode class detail: %v", err)
		}
		var response map[string]any
		if err := json.Unmarshal(body, &response); err != nil {
			t.Fatalf("decode class detail: %v", err)
		}
		if _, exists := response["multi_classing"]; exists {
			t.Error("class detail repeats multiclass rules outside the entry event")
		}
		entry := response["progression"].(map[string]any)["events"].([]any)[1].(map[string]any)
		if entry["type"] != classes.MulticlassEntryEvent {
			t.Fatalf("event type = %v, want multiclass_entry", entry["type"])
		}
		eligibility := entry["eligibility"].(map[string]any)
		prerequisiteOptions := eligibility["prerequisite_options"].(map[string]any)
		from := prerequisiteOptions["from"].(map[string]any)
		if prerequisiteOptions["choose"] != float64(1) || len(from["options"].([]any)) != 2 {
			t.Errorf("multiclass OR prerequisites = %v, want one of STR or DEX", prerequisiteOptions)
		}
	})

	t.Run("uses one feature definition referenced by level events", func(t *testing.T) {
		class := classes.Class{
			Slug: "barbarian", Name: "Barbarian", HitDie: 12,
			FeatureDefinitions: []classes.Feature{{ID: "rage", Name: "Rage", Description: []string{"Enter a rage."}}},
			Events: []classes.ClassEvent{{Type: classes.ClassLevelEvent, Level: 1, Grants: classes.ClassEventGrants{
				FeatureIDs: []string{"rage"},
			}}},
			Progression: &classes.Progression{
				Levels:     []classes.Level{{Number: 1, Features: []classes.Feature{{ID: "rage", Name: "Rage", Description: []string{"Enter a rage."}}}}},
				Subclasses: []classes.Subclass{{Slug: "berserker", Name: "Berserker", Levels: []classes.Level{{Number: 3, Features: []classes.Feature{{ID: "rage", Name: "Rage", Description: []string{"Enter a rage."}}}}}}},
			},
		}
		body, err := json.Marshal(classDetail(class))
		if err != nil {
			t.Fatalf("encode class detail: %v", err)
		}
		var response map[string]any
		if err := json.Unmarshal(body, &response); err != nil {
			t.Fatalf("decode class detail: %v", err)
		}
		if _, exists := response["creation"]; exists {
			t.Error("class detail duplicates starting skill lists in creation")
		}
		features := response["progression"].(map[string]any)["features"].([]any)
		if len(features) != 1 || !reflect.DeepEqual(features[0].(map[string]any)["description"], []any{"Enter a rage."}) {
			t.Errorf("feature definitions = %v, want one full definition", features)
		}
		progression := response["progression"].(map[string]any)
		if _, exists := progression["levels"]; exists {
			t.Error("progression repeats features that already have shared definitions")
		}
		subclasses := progression["subclasses"].([]any)
		if _, exists := subclasses[0].(map[string]any)["levels"]; exists {
			t.Error("subclass detail repeats features that already have shared definitions")
		}
		event := response["progression"].(map[string]any)["events"].([]any)[0].(map[string]any)
		grants := event["grants"].(map[string]any)
		if !reflect.DeepEqual(grants["feature_ids"], []any{"rage"}) {
			t.Errorf("level event feature references = %v, want [rage]", grants["feature_ids"])
		}
	})

	t.Run("returns event grants and shared feature definitions", func(t *testing.T) {
		svc := &mockService{
			getClassFunc: func(_ context.Context, id, _ string) (*classes.Class, error) {
				return &classes.Class{
					Slug: id, Name: "Barbarian", HitDie: 12,
					Events: []classes.ClassEvent{{
						Type:    classes.StartingClassEvent,
						Grants:  classes.ClassEventGrants{SkillProficiencies: []string{"athletics"}},
						Choices: []classes.ClassEventChoice{{Pool: "skills", Count: 2, EligibleIDs: []string{"perception", "survival"}}},
					}},
					FeatureDefinitions: []classes.Feature{{ID: "rage", Name: "Rage", Description: []string{"Enter a rage."}}},
				}, nil
			},
		}
		r := chi.NewRouter()
		r.Mount("/classes", NewHandler(svc).Routes())
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/classes/barbarian", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET class detail returned %d", rec.Code)
		}
		var response map[string]any
		if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
			t.Fatalf("decode class response: %v", err)
		}
		events := response["progression"].(map[string]any)["events"].([]any)
		event := events[0].(map[string]any)
		if event["type"] != "starting_class" {
			t.Errorf("event type = %v, want starting_class", event["type"])
		}
		grants := event["grants"].(map[string]any)
		if !reflect.DeepEqual(grants["skill_proficiencies"], []any{"athletics"}) {
			t.Errorf("granted skill proficiencies = %v, want [athletics]", grants["skill_proficiencies"])
		}
		if got := response["progression"].(map[string]any)["features"].([]any)[0].(map[string]any)["slug"]; got != "rage" {
			t.Errorf("feature definition ID = %v, want rage", got)
		}
	})

	t.Run("typed detail contract covers event grants and multiclass rules", func(t *testing.T) {
		savingThrows := []classes.Reference{{Slug: "str", Name: "STR"}}
		proficiencies := []classes.Reference{{Slug: "martial-weapons", Name: "Martial Weapons"}}
		class := classes.Class{
			Slug: "barbarian", Name: "Barbarian", HitDie: 12,
			ClassFields: classes.ClassFields{
				SavingThrows:  &savingThrows,
				Proficiencies: &proficiencies,
				MultiClassing: &classes.MultiClassing{Prerequisites: &[]classes.MultiClassPrerequisite{{
					AbilityScore: classes.Reference{Slug: "str", Name: "STR"}, MinimumScore: 13,
				}}},
			},
			Events: []classes.ClassEvent{
				{Type: classes.StartingClassEvent, Grants: classes.ClassEventGrants{
					SkillProficiencies: []string{"athletics"}, SavingThrows: savingThrows,
				}},
				{Type: classes.MulticlassEntryEvent, Eligibility: &classes.ClassEligibility{
					Prerequisites: []classes.MultiClassPrerequisite{{AbilityScore: classes.Reference{Slug: "str", Name: "STR"}, MinimumScore: 13}},
				}},
			},
			Progression: &classes.Progression{},
		}
		response := classDetail(class)
		body, err := json.Marshal(response)
		if err != nil {
			t.Fatalf("encode class response: %v", err)
		}
		var got map[string]any
		if err := json.Unmarshal(body, &got); err != nil {
			t.Fatalf("decode class response: %v", err)
		}
		event := got["progression"].(map[string]any)["events"].([]any)[0].(map[string]any)
		grants := event["grants"].(map[string]any)
		if !reflect.DeepEqual(grants["skill_proficiencies"], []any{"athletics"}) {
			t.Errorf("starting event skills = %v, want [athletics]", grants["skill_proficiencies"])
		}
		if !reflect.DeepEqual(grants["saving_throws"], []any{map[string]any{"slug": "str", "name": "STR"}}) {
			t.Errorf("event saving throws = %v, want [str]", grants["saving_throws"])
		}
		if _, ok := got["multi_classing"]; ok {
			t.Error("multiclass rules should be represented only on the entry event")
		}
		entryEligibility := got["progression"].(map[string]any)["events"].([]any)[1].(map[string]any)["eligibility"].(map[string]any)
		if len(entryEligibility["prerequisites"].([]any)) != 1 {
			t.Errorf("multiclass eligibility = %v, want the STR prerequisite", entryEligibility)
		}
	})

	t.Run("empty event fields are arrays", func(t *testing.T) {
		body, err := json.Marshal(classDetail(classes.Class{Progression: &classes.Progression{}}))
		if err != nil {
			t.Fatalf("encode class response: %v", err)
		}
		var response map[string]any
		if err := json.Unmarshal(body, &response); err != nil {
			t.Fatalf("decode class response: %v", err)
		}
		for _, key := range []string{"features", "events"} {
			if got := response["progression"].(map[string]any)[key]; !reflect.DeepEqual(got, []any{}) {
				t.Errorf("%s = %v, want an empty array", key, got)
			}
		}
	})

	t.Run("returns starting skill proficiency IDs and choices", func(t *testing.T) {
		svc := &mockService{
			getClassFunc: func(_ context.Context, id, _ string) (*classes.Class, error) {
				return &classes.Class{
					Slug: id, Name: "Barbarian", HitDie: 12,
					Events: []classes.ClassEvent{{Type: classes.StartingClassEvent,
						Grants:  classes.ClassEventGrants{SkillProficiencies: []string{"athletics"}},
						Choices: []classes.ClassEventChoice{{Pool: "skill_proficiencies", Count: 2, EligibleIDs: []string{"animal-handling", "perception"}}},
					}},
					Progression: &classes.Progression{},
				}, nil
			},
		}
		r := chi.NewRouter()
		r.Mount("/classes", NewHandler(svc).Routes())
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/classes/barbarian", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("expected status 200, got %d", rec.Code)
		}
		var response map[string]any
		if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
			t.Fatalf("failed to decode response: %v", err)
		}
		event := response["progression"].(map[string]any)["events"].([]any)[0].(map[string]any)
		grants := event["grants"].(map[string]any)
		if got := grants["skill_proficiencies"]; !reflect.DeepEqual(got, []any{"athletics"}) {
			t.Errorf("starting skill proficiencies = %v, want [athletics]", got)
		}
		choices := event["choices"].([]any)
		choice := choices[0].(map[string]any)
		if choice["count"] != float64(2) || !reflect.DeepEqual(choice["eligible_ids"], []any{"animal-handling", "perception"}) {
			t.Errorf("starting skill choice = %v, want count 2 and eligible skill IDs", choice)
		}
	})

	t.Run("success", func(t *testing.T) {
		svc := &mockService{
			getClassFunc: func(_ context.Context, id, _ string) (*classes.Class, error) {
				if id == "barbarian" {
					return &classes.Class{Slug: "barbarian", Name: "Barbarian", HitDie: 12}, nil
				}
				return nil, nil
			},
		}

		handler := NewHandler(svc)
		r := chi.NewRouter()
		r.Mount("/classes", handler.Routes())

		req := httptest.NewRequest(http.MethodGet, "/classes/barbarian", nil)
		rec := httptest.NewRecorder()

		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", rec.Code)
		}

		var response map[string]any
		if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
			t.Fatalf("failed to decode response: %v", err)
		}

		if response["slug"] != "barbarian" {
			t.Errorf("expected slug 'barbarian', got %v", response["slug"])
		}
	})

	t.Run("not found", func(t *testing.T) {
		svc := &mockService{
			getClassFunc: func(_ context.Context, id, _ string) (*classes.Class, error) {
				return nil, classes.ErrClassNotFound(id)
			},
		}

		handler := NewHandler(svc)
		r := chi.NewRouter()
		r.Mount("/classes", handler.Routes())

		req := httptest.NewRequest(http.MethodGet, "/classes/nonexistent", nil)
		rec := httptest.NewRecorder()

		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Errorf("expected status 404, got %d", rec.Code)
		}
	})
}

func TestSubclassResponse_PreservesEditionSpecificDescriptionShape(t *testing.T) {
	t.Run("2024 description is a string under the legacy field", func(t *testing.T) {
		body, err := json.Marshal(subclassResponse(classes.Subclass{
			Slug: "berserker", Name: "Berserker",
			SubclassFields: classes.SubclassFields{Summary: "Rage", Description: "A subclass description."},
		}))
		if err != nil {
			t.Fatalf("encode subclass response: %v", err)
		}
		var got map[string]any
		if err := json.Unmarshal(body, &got); err != nil {
			t.Fatalf("decode subclass response: %v", err)
		}
		if got["description"] != "A subclass description." {
			t.Errorf("description = %v, want the source description string", got["description"])
		}
		if _, ok := got["descrizione"]; ok {
			t.Error("Italian response field is not part of the class contract")
		}
	})
	t.Run("2014 spell reference keeps its legacy field", func(t *testing.T) {
		spellGrants := []classes.SubclassSpell{{
			Prerequisites: &[]classes.SubclassSpellPrerequisite{{Slug: "fighter-3", Type: "level", Name: "Fighter 3"}},
			Spell:         classes.Reference{Slug: "shield", Name: "Shield"},
		}}
		body, err := json.Marshal(subclassResponse(classes.Subclass{
			Slug: "eldritch-knight", Name: "Eldritch Knight",
			SubclassFields: classes.SubclassFields{Spells: &spellGrants},
		}))
		if err != nil {
			t.Fatalf("encode subclass response: %v", err)
		}
		var got map[string]any
		if err := json.Unmarshal(body, &got); err != nil {
			t.Fatalf("decode subclass response: %v", err)
		}
		spells, ok := got["spells"].([]any)
		if !ok || len(spells) != 1 {
			t.Fatalf("spells = %v, want one typed spell grant", got["spells"])
		}
		spell := spells[0].(map[string]any)
		if spell["spell"].(map[string]any)["slug"] != "shield" {
			t.Errorf("spell = %v, want slug shield", spell["spell"])
		}
	})
}

func TestHandler_ListSubclasses(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc := &mockService{
			listSubclassesFunc: func(_ context.Context, classID string, _ shared.CursorListFilter) ([]classes.Subclass, bool, error) {
				if classID == "barbarian" {
					return []classes.Subclass{
						{Slug: "berserker", Name: "Berserker"},
					}, false, nil
				}
				return nil, false, nil
			},
		}

		handler := NewHandler(svc)
		r := chi.NewRouter()
		r.Mount("/classes", handler.Routes())

		req := httptest.NewRequest(http.MethodGet, "/classes/barbarian/subclasses", nil)
		rec := httptest.NewRecorder()

		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", rec.Code)
		}

		var response ListSubclassesResponse
		if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
			t.Fatalf("failed to decode response: %v", err)
		}

		if len(response.Subclasses) != 1 {
			t.Errorf("expected 1 element, got %d", len(response.Subclasses))
		}
	})

	t.Run("parent not found", func(t *testing.T) {
		svc := &mockService{
			listSubclassesFunc: func(_ context.Context, classID string, _ shared.CursorListFilter) ([]classes.Subclass, bool, error) {
				return nil, false, classes.ErrClassNotFound(classID)
			},
		}

		handler := NewHandler(svc)
		r := chi.NewRouter()
		r.Mount("/classes", handler.Routes())

		req := httptest.NewRequest(http.MethodGet, "/classes/nonexistent/subclasses", nil)
		rec := httptest.NewRecorder()

		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Errorf("expected status 404, got %d", rec.Code)
		}
	})
}

func TestHandler_GetSubclass(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		svc := &mockService{
			getSubclassFunc: func(_ context.Context, classID, subclassID string) (*classes.Subclass, error) {
				if classID == "barbarian" && subclassID == "berserker" {
					return &classes.Subclass{
						Slug: "berserker",
						Name: "Berserker",
					}, nil
				}
				return nil, nil
			},
		}

		handler := NewHandler(svc)
		r := chi.NewRouter()
		r.Mount("/classes", handler.Routes())

		req := httptest.NewRequest(http.MethodGet, "/classes/barbarian/subclasses/berserker", nil)
		rec := httptest.NewRecorder()

		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("expected status 200, got %d", rec.Code)
		}

		var response map[string]any
		if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
			t.Fatalf("failed to decode response: %v", err)
		}

		if response["slug"] != "berserker" {
			t.Errorf("expected slug 'berserker', got '%s'", response["slug"])
		}
	})

	t.Run("parent not found", func(t *testing.T) {
		svc := &mockService{
			getSubclassFunc: func(_ context.Context, classID, _ string) (*classes.Subclass, error) {
				return nil, classes.ErrClassNotFound(classID)
			},
		}

		handler := NewHandler(svc)
		r := chi.NewRouter()
		r.Mount("/classes", handler.Routes())

		req := httptest.NewRequest(http.MethodGet, "/classes/nonexistent/subclasses/berserker", nil)
		rec := httptest.NewRecorder()

		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Errorf("expected status 404, got %d", rec.Code)
		}
	})

	t.Run("subclass not found", func(t *testing.T) {
		svc := &mockService{
			getSubclassFunc: func(_ context.Context, _, subclassID string) (*classes.Subclass, error) {
				return nil, classes.ErrSubclassNotFound(subclassID)
			},
		}

		handler := NewHandler(svc)
		r := chi.NewRouter()
		r.Mount("/classes", handler.Routes())

		req := httptest.NewRequest(http.MethodGet, "/classes/barbarian/subclasses/nonexistent", nil)
		rec := httptest.NewRecorder()

		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Errorf("expected status 404, got %d", rec.Code)
		}
	})
}

func TestClassDetailLanguage(t *testing.T) {
	for _, tc := range []struct{ header, want string }{
		{"", "en"}, {"en", "en"}, {"it", "it"}, {"en;q=0.5, it-IT", "it"}, {"fr", "en"},
	} {
		t.Run(tc.header, func(t *testing.T) {
			var got string
			svc := &mockService{getClassFunc: func(_ context.Context, slug, lang string) (*classes.Class, error) {
				got = lang
				return &classes.Class{Slug: slug, Progression: &classes.Progression{}}, nil
			}}
			req := httptest.NewRequest(http.MethodGet, "/barbarian", nil)
			req.Header.Set("Accept-Language", tc.header)
			w := httptest.NewRecorder()
			NewHandler(svc).Routes().ServeHTTP(w, req)
			if w.Code != http.StatusOK || got != tc.want {
				t.Errorf("status %d, language %q; want 200, %q", w.Code, got, tc.want)
			}
		})
	}
}

func TestClassDetailVariesByLanguage(t *testing.T) {
	svc := &mockService{getClassFunc: func(_ context.Context, slug, _ string) (*classes.Class, error) {
		return &classes.Class{Slug: slug, Progression: &classes.Progression{}}, nil
	}}
	w := httptest.NewRecorder()
	NewHandler(svc).Routes().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/barbarian", nil))
	if got := w.Header().Get("Vary"); got != "Accept-Language" {
		t.Errorf("Vary = %q, want Accept-Language", got)
	}
}
