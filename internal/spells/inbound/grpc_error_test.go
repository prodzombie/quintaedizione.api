package inbound

import (
	"context"
	"errors"
	"net/url"
	"testing"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/spells/v1"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
	"github.com/prodzombie/quintaedizione.api/internal/shared"
	"github.com/prodzombie/quintaedizione.api/internal/spells"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestSpellsListFailure(t *testing.T) {
	h := NewGRPCHandler(nil, func(context.Context, int32, string, url.Values) ([]platformmongo.Summary, string, error) {
		return nil, "", errors.New("private storage failure")
	})
	_, err := h.ListSpells(t.Context(), &pb.ListSpellsRequest{})
	if status.Code(err) != codes.Internal || status.Convert(err).Message() == "private storage failure" {
		t.Fatalf("ListSpells error = %v, want internal status without storage details", err)
	}
}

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
