package inbound

import (
	"testing"

	featsv1 "github.com/prodzombie/quintaedizione.api/api/proto/feats/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestGetFeatRejectsInvalidSlug(t *testing.T) {
	handler := NewGRPCHandler(nil, nil)
	_, err := handler.GetFeat(t.Context(), &featsv1.GetFeatRequest{Slug: "bad.slug"})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("invalid slug: got %v, want InvalidArgument", err)
	}
}
