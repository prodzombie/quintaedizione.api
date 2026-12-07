package inbound

import (
	"context"
	"errors"
	"testing"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/proficiencies/v1"
	"github.com/prodzombie/quintaedizione.api/internal/proficiencies"
	"github.com/prodzombie/quintaedizione.api/internal/shared"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestProficiencyLookupStatus(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want codes.Code
	}{
		{shared.NewNotFoundError("proficiency", "absent"), codes.NotFound},
		{context.Canceled, codes.Canceled},
		{context.DeadlineExceeded, codes.DeadlineExceeded},
		{errors.New("private storage failure"), codes.Internal},
	} {
		h := NewGRPCHandler(detailFunc(func(context.Context, string) (*proficiencies.Proficiency, error) { return nil, tc.err }), nil)
		_, err := h.GetProficiency(t.Context(), &pb.GetProficiencyRequest{Slug: "absent"})
		if status.Code(err) != tc.want {
			t.Errorf("%v returned %v, want %v", tc.err, err, tc.want)
		}
	}
}

func TestInvalidProficiencySlug(t *testing.T) {
	h := NewGRPCHandler(detailFunc(func(context.Context, string) (*proficiencies.Proficiency, error) {
		t.Fatal("invalid slug reached detail service")
		return nil, nil
	}), nil)
	_, err := h.GetProficiency(t.Context(), &pb.GetProficiencyRequest{Slug: "bad.slug"})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("GetProficiency = %v, want InvalidArgument", err)
	}
}
