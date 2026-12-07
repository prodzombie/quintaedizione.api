package inbound

import (
	"context"
	"errors"
	"testing"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/spells/v1"
	"github.com/prodzombie/quintaedizione.api/internal/shared"
	"github.com/prodzombie/quintaedizione.api/internal/spells"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestSpellLookupStatus(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want codes.Code
	}{
		{shared.NewNotFoundError("spell", "absent"), codes.NotFound},
		{context.Canceled, codes.Canceled},
		{context.DeadlineExceeded, codes.DeadlineExceeded},
		{errors.New("private storage failure"), codes.Internal},
	} {
		h := NewGRPCHandler(detailFunc(func(context.Context, string) (*spells.Spell, error) { return nil, tc.err }), nil)
		_, err := h.GetSpell(t.Context(), &pb.GetSpellRequest{Slug: "absent"})
		if status.Code(err) != tc.want {
			t.Errorf("%v returned %v, want %v", tc.err, err, tc.want)
		}
	}
}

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
