package inbound

import (
	"context"
	"testing"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/spells/v1"
	"github.com/prodzombie/quintaedizione.api/internal/spells"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestInvalidSpellSlug(t *testing.T) {
	h := NewGRPCHandler(detailFunc(func(context.Context, string) (*spells.Spell, error) {
		t.Fatal("invalid slug reached detail service")
		return nil, nil
	}), nil)
	_, err := h.GetSpell(t.Context(), &pb.GetSpellRequest{Slug: "bad.slug"})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("GetSpell = %v, want InvalidArgument", err)
	}
}
