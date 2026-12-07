package inbound

import (
	"testing"

	conditionsv1 "github.com/prodzombie/quintaedizione.api/api/proto/conditions/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestGetConditionRejectsInvalidSlug(t *testing.T) {
	handler := NewGRPCHandler(nil, nil)
	_, err := handler.GetCondition(t.Context(), &conditionsv1.GetConditionRequest{Slug: "bad.slug"})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("invalid slug: got %v, want InvalidArgument", err)
	}
}
