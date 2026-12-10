package classes

import (
	"context"
	"testing"

	"github.com/prodzombie/quintaedizione.api/internal/shared"
)

var benchClasses = []Class{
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

var benchSubclasses = []Subclass{
	{Slug: "berserker", Name: "Berserker"},
	{Slug: "totem", Name: "Totem"},
}

func BenchmarkService_ListClasses(b *testing.B) {
	repo := &MockRepository{
		ListFunc: func(_ context.Context, _ ClassesListFilter) ([]Class, bool, error) {
			return benchClasses, false, nil
		},
	}
	svc := NewService(repo, newTestLogger())
	ctx := context.Background()
	filter := ClassesListFilter{ListFilter: shared.ListFilter{Limit: 20}}

	for b.Loop() {
		_, _, _ = svc.ListClasses(ctx, filter)
	}
}

func BenchmarkService_GetClass(b *testing.B) {
	class := &benchClasses[0]
	repo := &MockRepository{
		GetByIDFunc: func(_ context.Context, _ string) (*Class, error) {
			return class, nil
		},
	}
	svc := NewService(repo, newTestLogger())
	ctx := context.Background()

	for b.Loop() {
		_, _ = svc.GetClass(ctx, "barbarian")
	}
}

func BenchmarkService_ListSubclasses(b *testing.B) {
	parentClass := &benchClasses[0]
	repo := &MockRepository{
		GetByIDFunc: func(_ context.Context, _ string) (*Class, error) {
			return parentClass, nil
		},
		ListSubclassesFunc: func(_ context.Context, _ string, _ shared.CursorListFilter) ([]Subclass, bool, error) {
			return benchSubclasses, false, nil
		},
	}
	svc := NewService(repo, newTestLogger())
	ctx := context.Background()
	filter := shared.CursorListFilter{ListFilter: shared.ListFilter{Limit: 20}}

	for b.Loop() {
		_, _, _ = svc.ListSubclasses(ctx, "barbarian", filter)
	}
}

func BenchmarkService_GetSubclass(b *testing.B) {
	parentClass := &benchClasses[0]
	subclass := &benchSubclasses[0]
	repo := &MockRepository{
		GetByIDFunc: func(_ context.Context, _ string) (*Class, error) {
			return parentClass, nil
		},
		GetSubclassByIDFunc: func(_ context.Context, _, _ string) (*Subclass, error) {
			return subclass, nil
		},
	}
	svc := NewService(repo, newTestLogger())
	ctx := context.Background()

	for b.Loop() {
		_, _ = svc.GetSubclass(ctx, "barbarian", "berserker")
	}
}
