package inbound

import (
	"context"
	"testing"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/monsters/v1"
	"github.com/prodzombie/quintaedizione.api/internal/monsters"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestInvalidMonsterSlug(t *testing.T) {
	h := NewGRPCHandler(detailFunc(func(context.Context, string) (*monsters.Monster, error) {
		t.Fatal("invalid slug reached detail service")
		return nil, nil
	}), nil)
	_, err := h.GetMonster(t.Context(), &pb.GetMonsterRequest{Slug: "bad.slug"})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("GetMonster = %v, want InvalidArgument", err)
	}
}
