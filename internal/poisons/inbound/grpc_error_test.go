package inbound

import (
	"context"
	"testing"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/poisons/v1"
	"github.com/prodzombie/quintaedizione.api/internal/poisons"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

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
