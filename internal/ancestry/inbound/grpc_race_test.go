package inbound

import (
	"context"
	pb "github.com/prodzombie/quintaedizione.api/api/proto/ancestry/v1"
	"github.com/prodzombie/quintaedizione.api/internal/ancestry"
	"testing"
)

type raceRepo struct {
	ancestry.Repository
	t *testing.T
}

func (r raceRepo) Find(ctx context.Context, slug string) (*ancestry.Parent, error) {
	if ctx != r.t.Context() || slug != "dwarf" {
		r.t.Fatal("unexpected lookup", slug)
	}

	return &ancestry.Parent{Slug: slug, Name: "Dwarf", Speed: 25}, nil
}

func TestGetRaceDetail(t *testing.T) {
	svc := ancestry.NewService(raceRepo{t: t}, "5e")
	handler := &GRPCHandler{service: svc}
	response, err := handler.GetRace(t.Context(), &pb.GetRaceRequest{Slug: "dwarf"})
	if err != nil {
		t.Fatal(err)
	}
	detail := response.GetRace()
	if detail.GetSlug() != "dwarf" || detail.GetName() != "Dwarf" || detail.GetSpeed() != 25 {
		t.Fatalf("GetRace returned %v", detail)
	}
}
