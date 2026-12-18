package inbound

import (
	"context"
	"errors"
	pb "github.com/prodzombie/quintaedizione.api/api/proto/backgrounds/v1"
	"github.com/prodzombie/quintaedizione.api/internal/backgrounds"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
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

	items := []backgrounds.Option{{
		Type: "counted_reference", OfKind: "equipment-categories",
		Of: &backgrounds.Reference{Slug: "holy-symbols", Name: "Simboli sacri"},
	}}
	return &backgrounds.Background{
		Slug: slug, Name: "Acolyte", Feat: &backgrounds.Reference{Slug: "magic-initiate", Name: "Magic Initiate"},
		EquipmentOptions: &[]backgrounds.Choice{{Type: "equipment", From: backgrounds.OptionSet{Type: "options_array", Options: &items}}},
	}, nil
}

func TestGetBackgroundDetail(t *testing.T) {
	svc := backgrounds.NewService(backgroundRepo{t: t})
	handler := &GRPCHandler{service: svc}
	response, err := handler.GetBackground(t.Context(), &pb.GetBackgroundRequest{Slug: "acolyte"})
	if err != nil {
		t.Fatal(err)
	}
	detail := response.GetBackground()
	if detail.GetSlug() != "acolyte" || detail.GetName() != "Acolyte" || detail.GetBenefits().GetFeat().GetSlug() != "magic-initiate" || detail.GetBenefits().GetFeat().GetName() != "Magic Initiate" {
		t.Fatalf("GetBackground returned %v", detail)
	}
	if got := detail.GetStartingEquipment().GetOptions()[0].GetFrom().GetOptions()[0].GetOfKind(); got != "equipment-categories" {
		t.Fatalf("counted reference kind = %q, want equipment-categories", got)
	}
}

type backgroundErrorRepo struct {
	backgrounds.Repository
	err error
}

func (r backgroundErrorRepo) Find(context.Context, string) (*backgrounds.Background, error) {
	return nil, r.err
}
func TestGetBackgroundReadStatus(t *testing.T) {
	for _, tt := range []struct {
		err  error
		want codes.Code
	}{
		{nil, codes.NotFound}, {context.Canceled, codes.Canceled}, {context.DeadlineExceeded, codes.DeadlineExceeded}, {errors.New("storage failed"), codes.Internal},
	} {
		handler := &GRPCHandler{service: backgrounds.NewService(backgroundErrorRepo{err: tt.err})}
		_, err := handler.GetBackground(t.Context(), &pb.GetBackgroundRequest{Slug: "missing"})
		if got := status.Code(err); got != tt.want {
			t.Errorf("when storage returns %v, got %v, want %v", tt.err, got, tt.want)
		}
	}
}

func TestGetBackgroundRejectsInvalidSlug(t *testing.T) {
	handler := &GRPCHandler{service: backgrounds.NewService(backgroundErrorRepo{})}
	for _, req := range []*pb.GetBackgroundRequest{nil, {Slug: "bad.slug"}} {
		_, err := handler.GetBackground(t.Context(), req)
		if status.Code(err) != codes.InvalidArgument {
			t.Errorf("GetBackground(%v) returned %v, want InvalidArgument", req, err)
		}
	}
}
