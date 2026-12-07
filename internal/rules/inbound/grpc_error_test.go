package inbound

import (
	"context"
	"errors"
	"testing"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/rules/v1"
	"github.com/prodzombie/quintaedizione.api/internal/rules"
	"github.com/prodzombie/quintaedizione.api/internal/shared"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestRuleLookupStatus(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want codes.Code
	}{
		{shared.NewNotFoundError("rule", "absent"), codes.NotFound},
		{context.Canceled, codes.Canceled},
		{context.DeadlineExceeded, codes.DeadlineExceeded},
		{errors.New("private storage failure"), codes.Internal},
	} {
		h := NewGRPCHandler(detailFunc(func(context.Context, string) (*rules.Rule, error) { return nil, tc.err }), nil)
		_, err := h.GetRule(t.Context(), &pb.GetRuleRequest{Slug: "absent"})
		if status.Code(err) != tc.want {
			t.Errorf("%v returned %v, want %v", tc.err, err, tc.want)
		}
	}
}

func TestInvalidRuleSlug(t *testing.T) {
	h := NewGRPCHandler(detailFunc(func(context.Context, string) (*rules.Rule, error) {
		t.Fatal("invalid slug reached detail service")
		return nil, nil
	}), nil)
	_, err := h.GetRule(t.Context(), &pb.GetRuleRequest{Slug: "bad.slug"})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("GetRule = %v, want InvalidArgument", err)
	}
}
