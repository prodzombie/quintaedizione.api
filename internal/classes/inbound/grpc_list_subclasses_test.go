package inbound

import (
	"context"
	"errors"
	pb "github.com/prodzombie/quintaedizione.api/api/proto/classes/v1"
	"github.com/prodzombie/quintaedizione.api/internal/classes"
	"github.com/prodzombie/quintaedizione.api/internal/shared"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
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

type subclassListErrorRepo struct {
	classes.Repository
	err error
}

func (r subclassListErrorRepo) GetByID(context.Context, string) (*classes.Class, error) {
	return nil, r.err
}
func TestListSubclassesReadStatus(t *testing.T) {
	for _, tt := range []struct {
		err  error
		want codes.Code
	}{
		{context.Canceled, codes.Canceled}, {context.DeadlineExceeded, codes.DeadlineExceeded}, {errors.New("storage failed"), codes.Internal}, {nil, codes.NotFound},
	} {
		handler := NewGRPCHandler(classes.NewService(subclassListErrorRepo{err: tt.err}, nil))
		_, err := handler.ListSubclasses(t.Context(), &pb.ListSubclassesRequest{ClassSlug: "barbarian"})
		if got := status.Code(err); got != tt.want {
			t.Errorf("when storage returns %v, got %v, want %v", tt.err, got, tt.want)
		}
	}
}

func TestListSubclassesRequiresValidParent(t *testing.T) {
	handler := NewGRPCHandler(classes.NewService(subclassListErrorRepo{}, nil))
	for _, req := range []*pb.ListSubclassesRequest{nil, {ClassSlug: "bad.slug"}} {
		_, err := handler.ListSubclasses(t.Context(), req)
		if status.Code(err) != codes.InvalidArgument {
			t.Errorf("ListSubclasses(%v) returned %v, want InvalidArgument", req, err)
		}
	}
}
