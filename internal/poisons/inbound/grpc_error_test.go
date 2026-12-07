package inbound

import (
	"context"
	"errors"
	"net/url"
	"testing"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/poisons/v1"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
	"github.com/prodzombie/quintaedizione.api/internal/poisons"
	"github.com/prodzombie/quintaedizione.api/internal/shared"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestPoisonsListFailure(t *testing.T) {
	h := NewGRPCHandler(nil, func(context.Context, int32, string, url.Values) ([]platformmongo.Summary, string, error) {
		return nil, "", errors.New("private storage failure")
	})
	_, err := h.ListPoisons(t.Context(), &pb.ListPoisonsRequest{})
	if status.Code(err) != codes.Internal || status.Convert(err).Message() == "private storage failure" {
		t.Fatalf("ListPoisons error = %v, want internal status without storage details", err)
	}
}

func TestPoisonLookupStatus(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want codes.Code
	}{
		{shared.NewNotFoundError("poison", "absent"), codes.NotFound},
		{context.Canceled, codes.Canceled},
		{context.DeadlineExceeded, codes.DeadlineExceeded},
		{errors.New("private storage failure"), codes.Internal},
	} {
		h := NewGRPCHandler(detailFunc(func(context.Context, string) (*poisons.Poison, error) { return nil, tc.err }), nil)
		_, err := h.GetPoison(t.Context(), &pb.GetPoisonRequest{Slug: "absent"})
		if status.Code(err) != tc.want {
			t.Errorf("%v returned %v, want %v", tc.err, err, tc.want)
		}
	}
}

func TestInvalidPoisonSlug(t *testing.T) {
	h := NewGRPCHandler(detailFunc(func(context.Context, string) (*poisons.Poison, error) {
		t.Fatal("invalid slug reached detail service")
		return nil, nil
	}), nil)
	_, err := h.GetPoison(t.Context(), &pb.GetPoisonRequest{Slug: "bad.slug"})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("GetPoison = %v, want InvalidArgument", err)
	}
}
