package inbound

import (
	"context"
	pb "github.com/prodzombie/quintaedizione.api/api/proto/backgrounds/v1"
	"github.com/prodzombie/quintaedizione.api/internal/backgrounds"
	"testing"
)

type backgroundRepo struct {
	backgrounds.Repository
	t *testing.T
}

func (r backgroundRepo) Find(ctx context.Context, slug string) (*backgrounds.Background, error) {
	if ctx != r.t.Context() || slug != "acolyte" {
		r.t.Fatal("unexpected lookup", slug)
	}

	return &backgrounds.Background{Slug: slug, Name: "Acolyte", Feat: &backgrounds.Reference{Slug: "magic-initiate", Name: "Magic Initiate"}}, nil
}

func TestGetBackgroundDetail(t *testing.T) {
	svc := backgrounds.NewService(backgroundRepo{t: t})
	handler := &GRPCHandler{service: svc}
	response, err := handler.GetBackground(t.Context(), &pb.GetBackgroundRequest{Slug: "acolyte"})
	if err != nil {
		t.Fatal(err)
	}
	detail := response.GetBackground()
	if detail.GetSlug() != "acolyte" || detail.GetName() != "Acolyte" || detail.GetFeat().GetSlug() != "magic-initiate" || detail.GetFeat().GetName() != "Magic Initiate" {
		t.Fatalf("GetBackground returned %v", detail)
	}
}
