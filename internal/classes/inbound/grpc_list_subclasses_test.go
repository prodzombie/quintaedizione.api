package inbound

import (
	"context"
	pb "github.com/prodzombie/quintaedizione.api/api/proto/classes/v1"
	"github.com/prodzombie/quintaedizione.api/internal/classes"
	"github.com/prodzombie/quintaedizione.api/internal/shared"
	"testing"
)

type subclassListRepo struct {
	classes.Repository
	t *testing.T
}

func (r subclassListRepo) GetByID(ctx context.Context, slug string) (*classes.Class, error) {
	if ctx != r.t.Context() || slug != "barbarian" {
		r.t.Fatal("incorrect parent", slug)
	}
	return &classes.Class{Slug: slug}, nil
}
func (r subclassListRepo) ListSubclasses(ctx context.Context, slug string, filter shared.ListFilter) ([]classes.Subclass, int, error) {
	if ctx != r.t.Context() || slug != "barbarian" {
		r.t.Fatal("incorrect subclass collection", slug)
	}
	return []classes.Subclass{{Slug: "berserker", Name: "Berserker"}}, 1, nil
}
func TestListSubclassesScope(t *testing.T) {
	handler := NewGRPCHandler(classes.NewService(subclassListRepo{t: t}, nil))
	response, err := handler.ListSubclasses(t.Context(), &pb.ListSubclassesRequest{ClassSlug: "barbarian"})
	if err != nil {
		t.Fatal(err)
	}
	items := response.GetItems()
	if len(items) != 1 || items[0].GetSlug() != "berserker" || items[0].GetName() != "Berserker" {
		t.Fatalf("ListSubclasses returned %v", items)
	}
}
