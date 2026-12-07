package inbound

import (
	"testing"

	damagetypesv1 "github.com/prodzombie/quintaedizione.api/api/proto/damagetypes/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestGetDamageTypeRejectsInvalidSlug(t *testing.T) {
	handler := NewGRPCHandler(nil, nil)
	_, err := handler.GetDamageType(t.Context(), &damagetypesv1.GetDamageTypeRequest{Slug: "bad.slug"})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("invalid slug: got %v, want InvalidArgument", err)
	}
}
