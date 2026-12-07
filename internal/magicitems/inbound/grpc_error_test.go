package inbound

import (
	"context"
	"errors"
	"net/url"
	"testing"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/magicitems/v1"
	"github.com/prodzombie/quintaedizione.api/internal/magicitems"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
	"github.com/prodzombie/quintaedizione.api/internal/shared"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestMagicItemsListFailure(t *testing.T) {
	h := NewGRPCHandler(nil, func(context.Context, int32, string, url.Values) ([]platformmongo.Summary, string, error) {
		return nil, "", errors.New("private storage failure")
	})
	_, err := h.ListMagicItems(t.Context(), &pb.ListMagicItemsRequest{})
	if status.Code(err) != codes.Internal || status.Convert(err).Message() == "private storage failure" {
		t.Fatalf("ListMagicItems error = %v, want internal status without storage details", err)
	}
}

func TestMagicItemLookupStatus(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want codes.Code
	}{
		{shared.NewNotFoundError("magic item", "absent"), codes.NotFound},
		{context.Canceled, codes.Canceled},
		{context.DeadlineExceeded, codes.DeadlineExceeded},
		{errors.New("private storage failure"), codes.Internal},
	} {
		h := NewGRPCHandler(detailFunc(func(context.Context, string) (*magicitems.MagicItem, error) { return nil, tc.err }), nil)
		_, err := h.GetMagicItem(t.Context(), &pb.GetMagicItemRequest{Slug: "absent"})
		if status.Code(err) != tc.want {
			t.Errorf("%v returned %v, want %v", tc.err, err, tc.want)
		}
	}
}

func TestInvalidMagicItemSlug(t *testing.T) {
	h := NewGRPCHandler(detailFunc(func(context.Context, string) (*magicitems.MagicItem, error) {
		t.Fatal("invalid slug reached detail service")
		return nil, nil
	}), nil)
	_, err := h.GetMagicItem(t.Context(), &pb.GetMagicItemRequest{Slug: "bad.slug"})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("GetMagicItem = %v, want InvalidArgument", err)
	}
}
