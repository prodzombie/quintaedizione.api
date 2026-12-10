package classes

import (
	"context"

	"github.com/prodzombie/quintaedizione.api/internal/shared"
)

type ClassesPosition = shared.ListPosition
type ClassesListFilter struct {
	shared.ListFilter
	After       *ClassesPosition
	SavingThrow string
}

type Repository interface {
	List(ctx context.Context, filter ClassesListFilter) ([]Class, bool, error)
	GetByID(ctx context.Context, id, language string) (*Class, error)
	LoadClassProgression(ctx context.Context, classID, language string) (ClassProgressionSource, error)
	ListSubclasses(ctx context.Context, classID string, filter shared.CursorListFilter) ([]Subclass, bool, error)
	GetSubclassByID(ctx context.Context, classID, subclassID string) (*Subclass, error)
}
