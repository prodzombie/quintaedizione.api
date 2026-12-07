package inbound

import (
	"context"
	"testing"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/proficiencies/v1"
	"github.com/prodzombie/quintaedizione.api/internal/proficiencies"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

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
