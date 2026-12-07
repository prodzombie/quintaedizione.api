package inbound

import (
	"testing"

	equipmentv1 "github.com/prodzombie/quintaedizione.api/api/proto/equipment/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestGetEquipmentRejectsInvalidSlug(t *testing.T) {
	handler := NewGRPCHandler(nil, nil)
	_, err := handler.GetEquipment(t.Context(), &equipmentv1.GetEquipmentRequest{Slug: "bad.slug"})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("invalid slug: got %v, want InvalidArgument", err)
	}
}
