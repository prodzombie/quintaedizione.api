package inbound

import (
	"context"
	pb "github.com/prodzombie/quintaedizione.api/api/proto/alignments/v1"
	"github.com/prodzombie/quintaedizione.api/internal/alignments"
	"testing"
)

type alignmentRepo struct {
	alignments.Repository
	t *testing.T
}

func (r alignmentRepo) GetBySlug(ctx context.Context, slug string) (*alignments.Alignment, error) {
	if ctx != r.t.Context() || slug != "lawful-good" {
		r.t.Fatal("unexpected lookup", slug)
	}

	return &alignments.Alignment{Slug: slug, Name: "Lawful Good", Abbreviation: "LG", Description: "Lawful Good creatures endeavor to do the right thing as expected by society."}, nil
}

func TestGetAlignmentDetail(t *testing.T) {
	svc := alignments.NewService(alignmentRepo{t: t})
	handler := &GRPCHandler{service: svc}
	response, err := handler.GetAlignment(t.Context(), &pb.GetAlignmentRequest{Slug: "lawful-good"})
	if err != nil {
		t.Fatal(err)
	}
	detail := response.GetAlignment()
	if detail.GetSlug() != "lawful-good" || detail.GetName() != "Lawful Good" || detail.GetAbbreviation() != "LG" || detail.GetDescription() != "Lawful Good creatures endeavor to do the right thing as expected by society." {
		t.Fatalf("GetAlignment returned %v", detail)
	}
}
