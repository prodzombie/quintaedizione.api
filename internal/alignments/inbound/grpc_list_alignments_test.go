package inbound

import (
	"context"
	pb "github.com/prodzombie/quintaedizione.api/api/proto/alignments/v1"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
	"testing"
)

func TestListAlignmentsScope(t *testing.T) {
	handler := &GRPCHandler{listAlignments: func(ctx context.Context) ([]platformmongo.Summary, error) {
		if ctx != t.Context() {
			t.Fatal("lost caller context")
		}
		return []platformmongo.Summary{{Slug: "lawful-good", Name: "Lawful Good"}}, nil
	}}
	response, err := handler.ListAlignments(t.Context(), &pb.ListAlignmentsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	items := response.GetItems()
	if len(items) != 1 || items[0].GetSlug() != "lawful-good" || items[0].GetName() != "Lawful Good" {
		t.Fatalf("ListAlignments returned %v", items)
	}
}
