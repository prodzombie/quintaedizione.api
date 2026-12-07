package classes

import (
	"context"

	"github.com/prodzombie/quintaedizione.api/internal/shared"
)

type ClassesPosition struct {
	Name string
	ID   string
}

type ClassesListFilter struct {
	shared.ListFilter
	After *ClassesPosition
}

type Repository interface {
	List(ctx context.Context, filter ClassesListFilter) ([]Class, bool, error)
	GetByID(ctx context.Context, id string) (*Class, error)
	LoadClassProgression(ctx context.Context, classID string) (ClassProgressionSource, error)
	ListSubclasses(ctx context.Context, classID string, filter shared.ListFilter) ([]Subclass, int, error)
	GetSubclassByID(ctx context.Context, classID, subclassID string) (*Subclass, error)
}
