package inbound

import (
	"context"
	pb "github.com/prodzombie/quintaedizione.api/api/proto/classes/v1"
	"github.com/prodzombie/quintaedizione.api/internal/classes"
	"testing"
)

type subclassRepo struct {
	classes.Repository
	t *testing.T
}

func (r subclassRepo) GetByID(ctx context.Context, slug string) (*classes.Class, error) {
	if ctx != r.t.Context() || slug != "barbarian" {
		r.t.Fatal("incorrect parent lookup", slug)
	}
	return &classes.Class{Slug: slug}, nil
}
func (r subclassRepo) GetSubclassByID(ctx context.Context, parent, slug string) (*classes.Subclass, error) {
	if ctx != r.t.Context() || parent != "barbarian" || slug != "path-of-the-berserker" {
		r.t.Fatal("unexpected lookup", slug)
	}

	return &classes.Subclass{Slug: slug, Name: "Path of the Berserker", SubclassFields: classes.SubclassFields{Flavor: "Primal Path"}}, nil
}

func TestGetSubclassDetail(t *testing.T) {
	svc := classes.NewService(subclassRepo{t: t}, nil)
	handler := &GRPCHandler{service: svc}
	response, err := handler.GetSubclass(t.Context(), &pb.GetSubclassRequest{ClassSlug: "barbarian", Slug: "path-of-the-berserker"})
	if err != nil {
		t.Fatal(err)
	}
	detail := response.GetSubclass()
	if detail.GetSlug() != "path-of-the-berserker" || detail.GetName() != "Path of the Berserker" || detail.GetFlavor() != "Primal Path" {
		t.Fatalf("GetSubclass returned %v", detail)
	}
}
