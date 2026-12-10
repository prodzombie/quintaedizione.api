package inbound

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"

	"github.com/prodzombie/quintaedizione.api/internal/classes"
	"github.com/prodzombie/quintaedizione.api/internal/shared"
)

var benchClasses = []classes.Class{
	{Slug: "barbarian", Name: "Barbarian", HitDie: 12},
	{Slug: "bard", Name: "Bard", HitDie: 8},
	{Slug: "cleric", Name: "Cleric", HitDie: 8},
	{Slug: "druid", Name: "Druid", HitDie: 8},
	{Slug: "fighter", Name: "Fighter", HitDie: 10},
	{Slug: "rogue", Name: "Rogue", HitDie: 8},
	{Slug: "wizard", Name: "Wizard", HitDie: 6},
	{Slug: "monk", Name: "Monk", HitDie: 8},
	{Slug: "paladin", Name: "Paladin", HitDie: 10},
	{Slug: "ranger", Name: "Ranger", HitDie: 10},
}

var benchSubclasses = []classes.Subclass{
	{Slug: "berserker", Name: "Berserker"},
	{Slug: "totem", Name: "Totem"},
}

func setupBenchHandler() http.Handler {
	svc := &mockService{
		listClassesFunc: func(_ context.Context, _ classes.ClassesListFilter) ([]classes.Class, bool, error) {
			return benchClasses, false, nil
		},
		getClassFunc: func(_ context.Context, _, _ string) (*classes.Class, error) {
			return &benchClasses[0], nil
		},
		listSubclassesFunc: func(_ context.Context, _ string, _ shared.ListFilter) ([]classes.Subclass, int, error) {
			return benchSubclasses, len(benchSubclasses), nil
		},
		getSubclassFunc: func(_ context.Context, _, _ string) (*classes.Subclass, error) {
			return &benchSubclasses[0], nil
		},
	}

	handler := NewHandler(svc)
	r := chi.NewRouter()
	r.Mount("/classes", handler.Routes())
	return r
}

func BenchmarkHandler_ListClasses(b *testing.B) {
	handler := setupBenchHandler()

	for b.Loop() {
		req := httptest.NewRequest(http.MethodGet, "/classes", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
	}
}

func BenchmarkHandler_ListClasses_WithParams(b *testing.B) {
	handler := setupBenchHandler()

	for b.Loop() {
		req := httptest.NewRequest(http.MethodGet, "/classes?name=bar&$limit=10&sort=desc", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
	}
}

func BenchmarkHandler_GetClass(b *testing.B) {
	handler := setupBenchHandler()

	for b.Loop() {
		req := httptest.NewRequest(http.MethodGet, "/classes/barbarian", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
	}
}

func BenchmarkHandler_ListSubclasses(b *testing.B) {
	handler := setupBenchHandler()

	for b.Loop() {
		req := httptest.NewRequest(http.MethodGet, "/classes/barbarian/subclasses", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
	}
}

func BenchmarkHandler_GetSubclass(b *testing.B) {
	handler := setupBenchHandler()

	for b.Loop() {
		req := httptest.NewRequest(http.MethodGet, "/classes/barbarian/subclasses/berserker", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
	}
}
