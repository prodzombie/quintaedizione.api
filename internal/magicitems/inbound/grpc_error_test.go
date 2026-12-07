package inbound

import (
	"context"
	"testing"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/magicitems/v1"
	"github.com/prodzombie/quintaedizione.api/internal/magicitems"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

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
