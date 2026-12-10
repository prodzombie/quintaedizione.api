package inbound

import (
	"context"
	"errors"
	"net/url"
	"testing"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/classes/v1"
	"github.com/prodzombie/quintaedizione.api/internal/classes"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type subclassListRepo struct {
	classes.Repository
	t *testing.T
}

func (r subclassListRepo) GetByID(ctx context.Context, slug, language string) (*classes.Class, error) {
	if ctx != r.t.Context() || slug != "barbarian" {
		r.t.Fatal("incorrect parent", slug)
	}
	return &classes.Class{Slug: slug}, nil
}

func TestListSubclassesScope(t *testing.T) {
	handler := NewGRPCHandler(classes.NewService(subclassListRepo{t: t}, nil), nil, func(ctx context.Context, size int32, token string, filters url.Values) ([]platformmongo.Summary, string, error) {
		if ctx != t.Context() || size != 0 || token != "" || filters.Get("class_slug") != "barbarian" {
			t.Fatal("unexpected scoped page query")
		}
		return []platformmongo.Summary{{Slug: "berserker", Name: "Berserker"}}, "", nil
	})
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

func (r subclassListErrorRepo) GetByID(context.Context, string, string) (*classes.Class, error) {
	return nil, r.err
}
func TestListSubclassesReadStatus(t *testing.T) {
	for _, tt := range []struct {
		err  error
		want codes.Code
	}{
		{context.Canceled, codes.Canceled}, {context.DeadlineExceeded, codes.DeadlineExceeded}, {errors.New("storage failed"), codes.Internal}, {nil, codes.NotFound},
	} {
		handler := NewGRPCHandler(classes.NewService(subclassListErrorRepo{err: tt.err}, nil), nil, nil)
		_, err := handler.ListSubclasses(t.Context(), &pb.ListSubclassesRequest{ClassSlug: "barbarian"})
		if got := status.Code(err); got != tt.want {
			t.Errorf("when storage returns %v, got %v, want %v", tt.err, got, tt.want)
		}
	}
}

func TestListSubclassesRequiresValidParent(t *testing.T) {
	handler := NewGRPCHandler(classes.NewService(subclassListErrorRepo{}, nil), nil, nil)
	for _, req := range []*pb.ListSubclassesRequest{nil, {ClassSlug: "bad.slug"}} {
		_, err := handler.ListSubclasses(t.Context(), req)
		if status.Code(err) != codes.InvalidArgument {
			t.Errorf("ListSubclasses(%v) returned %v, want InvalidArgument", req, err)
		}
	}
}

func TestListSubclassesForwardsPage(t *testing.T) {
	read := func(ctx context.Context, size int32, token string, filters url.Values) ([]platformmongo.Summary, string, error) {
		if ctx != t.Context() || size != 2 || token != "first" || len(filters) != 1 || filters.Get("class_slug") != "barbarian" {
			t.Fatalf("unexpected page query: size=%d token=%q filters=%v", size, token, filters)
		}
		return []platformmongo.Summary{{Slug: "second", Name: "Second"}}, "next", nil
	}
	handler := &GRPCHandler{service: classes.NewService(subclassListRepo{t: t}, nil), listSubclasses: read}
	response, err := handler.ListSubclasses(t.Context(), &pb.ListSubclassesRequest{ClassSlug: "barbarian", PageSize: 2, PageToken: "first"})
	if err != nil {
		t.Fatal(err)
	}
	if len(response.GetItems()) != 1 || response.GetItems()[0].GetSlug() != "second" || response.GetNextPageToken() != "next" {
		t.Fatalf("ListSubclasses returned %v", response)
	}
}
