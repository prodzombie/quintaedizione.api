package inbound

import (
	"context"
	"testing"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/rules/v1"
	"github.com/prodzombie/quintaedizione.api/internal/rules"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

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
