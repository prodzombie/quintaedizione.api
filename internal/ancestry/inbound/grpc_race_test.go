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

type raceErrorRepo struct {
	ancestry.Repository
	err error
}

func (r raceErrorRepo) Find(context.Context, string) (*ancestry.Parent, error) { return nil, r.err }
func TestGetRaceReadStatus(t *testing.T) {
	for _, tt := range []struct {
		err  error
		want codes.Code
	}{
		{nil, codes.NotFound}, {context.Canceled, codes.Canceled}, {context.DeadlineExceeded, codes.DeadlineExceeded}, {errors.New("storage failed"), codes.Internal},
	} {
		handler := &GRPCHandler{service: ancestry.NewService(raceErrorRepo{err: tt.err}, "5e")}
		_, err := handler.GetRace(t.Context(), &pb.GetRaceRequest{Slug: "missing"})
		if got := status.Code(err); got != tt.want {
			t.Errorf("when storage returns %v, got %v, want %v", tt.err, got, tt.want)
		}
	}
}

func TestGetRaceRejectsInvalidSlug(t *testing.T) {
	handler := &GRPCHandler{service: ancestry.NewService(raceErrorRepo{}, "5e")}
	for _, req := range []*pb.GetRaceRequest{nil, {Slug: "bad.slug"}} {
		_, err := handler.GetRace(t.Context(), req)
		if status.Code(err) != codes.InvalidArgument {
			t.Errorf("GetRace(%v) returned %v, want InvalidArgument", req, err)
		}
	}
}
