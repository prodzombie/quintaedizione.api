package inbound

import (
	"context"
	pb "github.com/prodzombie/quintaedizione.api/api/proto/ancestry/v1"
	"github.com/prodzombie/quintaedizione.api/internal/ancestry"
	"testing"
)

type speciesRepo struct {
	ancestry.Repository
	t *testing.T
}

func (r speciesRepo) Find(ctx context.Context, slug string) (*ancestry.Parent, error) {
	if ctx != r.t.Context() || slug != "dragonborn" {
		r.t.Fatal("unexpected lookup", slug)
	}

	return &ancestry.Parent{Slug: slug, Name: "Dragonborn", Speed: 30}, nil
}

func TestGetSpeciesDetail(t *testing.T) {
	svc := ancestry.NewService(speciesRepo{t: t}, "5.5e")
	handler := &GRPCHandler{service: svc}
	response, err := handler.GetSpecies(t.Context(), &pb.GetSpeciesRequest{Slug: "dragonborn"})
	if err != nil {
		t.Fatal(err)
	}
	detail := response.GetSpecies()
	if detail.GetSlug() != "dragonborn" || detail.GetName() != "Dragonborn" || detail.GetSpeed() != 30 {
		t.Fatalf("GetSpecies returned %v", detail)
	}
}
