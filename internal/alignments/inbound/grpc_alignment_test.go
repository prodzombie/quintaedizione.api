package inbound

import (
	"context"
	"errors"
	pb "github.com/prodzombie/quintaedizione.api/api/proto/alignments/v1"
	"github.com/prodzombie/quintaedizione.api/internal/alignments"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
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

	return &alignments.Alignment{Slug: slug, Name: "Lawful Good", Abbreviation: "LG", Description: []string{"Lawful Good creatures endeavor to do the right thing as expected by society."}}, nil
}

func TestGetAlignmentDetail(t *testing.T) {
	svc := alignments.NewService(alignmentRepo{t: t})
	handler := &GRPCHandler{service: svc}
	response, err := handler.GetAlignment(t.Context(), &pb.GetAlignmentRequest{Slug: "lawful-good"})
	if err != nil {
		t.Fatal(err)
	}
	detail := response.GetAlignment()
	if detail.GetSlug() != "lawful-good" || detail.GetName() != "Lawful Good" || detail.GetAbbreviation() != "LG" || len(detail.GetDescription()) != 1 || detail.GetDescription()[0] != "Lawful Good creatures endeavor to do the right thing as expected by society." {
		t.Fatalf("GetAlignment returned %v", detail)
	}
}

type alignmentErrorRepo struct {
	alignments.Repository
	err error
}

func (r alignmentErrorRepo) GetBySlug(context.Context, string) (*alignments.Alignment, error) {
	return nil, r.err
}
func TestGetAlignmentReadStatus(t *testing.T) {
	for _, tt := range []struct {
		err  error
		want codes.Code
	}{
		{nil, codes.NotFound}, {context.Canceled, codes.Canceled}, {context.DeadlineExceeded, codes.DeadlineExceeded}, {errors.New("storage failed"), codes.Internal},
	} {
		handler := &GRPCHandler{service: alignments.NewService(alignmentErrorRepo{err: tt.err})}
		_, err := handler.GetAlignment(t.Context(), &pb.GetAlignmentRequest{Slug: "missing"})
		if got := status.Code(err); got != tt.want {
			t.Errorf("when storage returns %v, got %v, want %v", tt.err, got, tt.want)
		}
	}
}

func TestGetAlignmentRejectsInvalidSlug(t *testing.T) {
	handler := &GRPCHandler{service: alignments.NewService(alignmentErrorRepo{})}
	for _, req := range []*pb.GetAlignmentRequest{nil, {Slug: "bad.slug"}} {
		_, err := handler.GetAlignment(t.Context(), req)
		if status.Code(err) != codes.InvalidArgument {
			t.Errorf("GetAlignment(%v) returned %v, want InvalidArgument", req, err)
		}
	}
}
