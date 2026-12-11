package inbound

import (
	"context"
	"errors"
	pb "github.com/prodzombie/quintaedizione.api/api/proto/classes/v1"
	"github.com/prodzombie/quintaedizione.api/internal/classes"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"testing"
)

type subclassRepo struct {
	classes.Repository
	t *testing.T
}

func (r subclassRepo) GetByID(ctx context.Context, slug, language string) (*classes.Class, error) {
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
	if detail.GetSlug() != "path-of-the-berserker" || detail.GetName() != "Path of the Berserker" || detail.GetFlavor() != "Primal Path" || detail.GetProgression() == nil {
		t.Fatalf("GetSubclass returned %v", detail)
	}
}

type subclassErrorRepo struct {
	classes.Repository
	err error
}

func (r subclassErrorRepo) GetByID(context.Context, string, string) (*classes.Class, error) {
	return &classes.Class{Slug: "barbarian"}, nil
}
func (r subclassErrorRepo) GetSubclassByID(context.Context, string, string) (*classes.Subclass, error) {
	return nil, r.err
}
func TestGetSubclassReadStatus(t *testing.T) {
	for _, tt := range []struct {
		err  error
		want codes.Code
	}{
		{nil, codes.NotFound}, {context.Canceled, codes.Canceled}, {context.DeadlineExceeded, codes.DeadlineExceeded}, {errors.New("storage failed"), codes.Internal},
	} {
		handler := &GRPCHandler{service: classes.NewService(subclassErrorRepo{err: tt.err}, nil)}
		_, err := handler.GetSubclass(t.Context(), &pb.GetSubclassRequest{ClassSlug: "barbarian", Slug: "missing"})
		if got := status.Code(err); got != tt.want {
			t.Errorf("when storage returns %v, got %v, want %v", tt.err, got, tt.want)
		}
	}
}

func TestGetSubclassRejectsInvalidSlug(t *testing.T) {
	handler := &GRPCHandler{service: classes.NewService(subclassErrorRepo{}, nil)}
	for _, req := range []*pb.GetSubclassRequest{{ClassSlug: "barbarian", Slug: "!"}, {ClassSlug: "!", Slug: "berserker"}} {
		_, err := handler.GetSubclass(t.Context(), req)
		if status.Code(err) != codes.InvalidArgument {
			t.Errorf("GetSubclass(%v) returned %v, want InvalidArgument", req, err)
		}
	}
}
