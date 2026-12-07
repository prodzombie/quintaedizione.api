package inbound

import (
	"context"
	"errors"
	"net/url"
	"testing"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/proficiencies/v1"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
	"github.com/prodzombie/quintaedizione.api/internal/proficiencies"
	"github.com/prodzombie/quintaedizione.api/internal/shared"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestProficienciesListFailure(t *testing.T) {
	h := NewGRPCHandler(nil, func(context.Context, int32, string, url.Values) ([]platformmongo.Summary, string, error) {
		return nil, "", errors.New("private storage failure")
	})
	_, err := h.ListProficiencies(t.Context(), &pb.ListProficienciesRequest{})
	if status.Code(err) != codes.Internal || status.Convert(err).Message() == "private storage failure" {
		t.Fatalf("ListProficiencies error = %v, want internal status without storage details", err)
	}
}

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
