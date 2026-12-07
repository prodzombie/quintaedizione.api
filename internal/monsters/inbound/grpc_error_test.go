package inbound

import (
	"context"
	"errors"
	"testing"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/monsters/v1"
	"github.com/prodzombie/quintaedizione.api/internal/monsters"
	"github.com/prodzombie/quintaedizione.api/internal/shared"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestMonsterLookupStatus(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want codes.Code
	}{
		{shared.NewNotFoundError("monster", "absent"), codes.NotFound},
		{context.Canceled, codes.Canceled},
		{context.DeadlineExceeded, codes.DeadlineExceeded},
		{errors.New("private storage failure"), codes.Internal},
	} {
		h := NewGRPCHandler(detailFunc(func(context.Context, string) (*monsters.Monster, error) { return nil, tc.err }), nil)
		_, err := h.GetMonster(t.Context(), &pb.GetMonsterRequest{Slug: "absent"})
		if status.Code(err) != tc.want {
			t.Errorf("%v returned %v, want %v", tc.err, err, tc.want)
		}
	}
}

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
