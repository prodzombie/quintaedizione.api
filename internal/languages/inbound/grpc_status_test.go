package inbound

import (
	"testing"

	languagesv1 "github.com/prodzombie/quintaedizione.api/api/proto/languages/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestGetLanguageRejectsInvalidSlug(t *testing.T) {
	handler := NewGRPCHandler(nil, nil)
	_, err := handler.GetLanguage(t.Context(), &languagesv1.GetLanguageRequest{Slug: "bad.slug"})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("invalid slug: got %v, want InvalidArgument", err)
	}
}
