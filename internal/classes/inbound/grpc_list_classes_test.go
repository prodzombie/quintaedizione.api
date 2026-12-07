package inbound

import (
	"context"
	"errors"
	pb "github.com/prodzombie/quintaedizione.api/api/proto/classes/v1"
	"github.com/prodzombie/quintaedizione.api/internal/classes"
	"testing"
)

type classListRepo struct {
	classes.Repository
	t *testing.T
}

func (r classListRepo) List(ctx context.Context, filter classes.ClassesListFilter) ([]classes.Class, bool, error) {
	if ctx != r.t.Context() || filter.Limit <= 0 {
		r.t.Fatal("incorrect class list query", filter)
	}
	return []classes.Class{{Slug: "barbarian", Name: "Barbarian"}}, false, nil
}
func TestListClassesScope(t *testing.T) {
	handler := NewGRPCHandler(classes.NewService(classListRepo{t: t}, nil))
	response, err := handler.ListClasses(t.Context(), &pb.ListClassesRequest{})
	if err != nil {
		t.Fatal(err)
	}
	items := response.GetItems()
	if len(items) != 1 || items[0].GetSlug() != "barbarian" || items[0].GetName() != "Barbarian" {
		t.Fatalf("ListClasses returned %v", items)
	}
}

type pagedClassRepo struct{ classes.Repository }

func (pagedClassRepo) List(ctx context.Context, filter classes.ClassesListFilter) ([]classes.Class, bool, error) {
	if filter.After == nil {
		return []classes.Class{{Slug: "fighter", Name: "Fighter"}}, true, nil
	}
	if filter.After.ID != "fighter" || filter.After.Name != "Fighter" {
		return nil, false, errors.New("unexpected cursor")
	}
	return []classes.Class{{Slug: "wizard", Name: "Wizard"}}, false, nil
}
func TestListClassesIncludesLaterPages(t *testing.T) {
	handler := NewGRPCHandler(classes.NewService(pagedClassRepo{}, nil))
	response, err := handler.ListClasses(t.Context(), &pb.ListClassesRequest{})
	if err != nil {
		t.Fatal(err)
	}
	items := response.GetItems()
	if len(items) != 2 || items[0].GetSlug() != "fighter" || items[1].GetSlug() != "wizard" {
		t.Fatalf("ListClasses returned %v", items)
	}
}
