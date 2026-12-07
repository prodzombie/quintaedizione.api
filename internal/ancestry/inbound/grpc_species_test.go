package inbound

import (
	"context"
	"errors"
	pb "github.com/prodzombie/quintaedizione.api/api/proto/ancestry/v1"
	"github.com/prodzombie/quintaedizione.api/internal/ancestry"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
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

type speciesErrorRepo struct {
	ancestry.Repository
	err error
}

func (r speciesErrorRepo) Find(context.Context, string) (*ancestry.Parent, error) { return nil, r.err }
func TestGetSpeciesReadStatus(t *testing.T) {
	for _, tt := range []struct {
		err  error
		want codes.Code
	}{
		{nil, codes.NotFound}, {context.Canceled, codes.Canceled}, {context.DeadlineExceeded, codes.DeadlineExceeded}, {errors.New("storage failed"), codes.Internal},
	} {
		handler := &GRPCHandler{service: ancestry.NewService(speciesErrorRepo{err: tt.err}, "5.5e")}
		_, err := handler.GetSpecies(t.Context(), &pb.GetSpeciesRequest{Slug: "missing"})
		if got := status.Code(err); got != tt.want {
			t.Errorf("when storage returns %v, got %v, want %v", tt.err, got, tt.want)
		}
	}
}

func TestGetSpeciesRejectsInvalidSlug(t *testing.T) {
	handler := &GRPCHandler{service: ancestry.NewService(speciesErrorRepo{}, "5.5e")}
	for _, req := range []*pb.GetSpeciesRequest{nil, {Slug: "bad.slug"}} {
		_, err := handler.GetSpecies(t.Context(), req)
		if status.Code(err) != codes.InvalidArgument {
			t.Errorf("GetSpecies(%v) returned %v, want InvalidArgument", req, err)
		}
	}
}
