package classes

import (
	"context"

	"github.com/prodzombie/quintaedizione.api/internal/shared"
)

type MockRepository struct {
	ListFunc                 func(ctx context.Context, filter ClassesListFilter) ([]Class, bool, error)
	GetByIDFunc              func(ctx context.Context, id string) (*Class, error)
	LoadClassProgressionFunc func(ctx context.Context, classID string) (ClassProgressionSource, error)
	ListSubclassesFunc       func(ctx context.Context, classID string, filter shared.CursorListFilter) ([]Subclass, bool, error)
	GetSubclassByIDFunc      func(ctx context.Context, classID, subclassID string) (*Subclass, error)
}

func (m *MockRepository) List(ctx context.Context, filter ClassesListFilter) ([]Class, bool, error) {
	if m.ListFunc != nil {
		return m.ListFunc(ctx, filter)
	}
	return nil, false, nil
}

func (m *MockRepository) GetByID(ctx context.Context, id, language string) (*Class, error) {
	if m.GetByIDFunc != nil {
		return m.GetByIDFunc(ctx, id)
	}
	return nil, nil
}

func (m *MockRepository) LoadClassProgression(ctx context.Context, classID, language string) (ClassProgressionSource, error) {
	if m.LoadClassProgressionFunc != nil {
		return m.LoadClassProgressionFunc(ctx, classID)
	}
	return ClassProgressionSource{}, nil
}

func (m *MockRepository) ListSubclasses(ctx context.Context, classID string, filter shared.CursorListFilter) ([]Subclass, bool, error) {
	if m.ListSubclassesFunc != nil {
		return m.ListSubclassesFunc(ctx, classID, filter)
	}
	return nil, false, nil
}

func (m *MockRepository) GetSubclassByID(ctx context.Context, classID, subclassID string) (*Subclass, error) {
	if m.GetSubclassByIDFunc != nil {
		return m.GetSubclassByIDFunc(ctx, classID, subclassID)
	}
	return nil, nil
}
