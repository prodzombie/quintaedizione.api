package inbound

import (
	"context"
	pb "github.com/prodzombie/quintaedizione.api/api/proto/backgrounds/v1"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
	"testing"
)

func TestListBackgroundsScope(t *testing.T) {
	handler := &GRPCHandler{listBackgrounds: func(ctx context.Context) ([]platformmongo.Summary, error) {
		if ctx != t.Context() {
			t.Fatal("lost caller context")
		}
		return []platformmongo.Summary{{Slug: "acolyte", Name: "Acolyte"}}, nil
	}}
	response, err := handler.ListBackgrounds(t.Context(), &pb.ListBackgroundsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	items := response.GetItems()
	if len(items) != 1 || items[0].GetSlug() != "acolyte" || items[0].GetName() != "Acolyte" {
		t.Fatalf("ListBackgrounds returned %v", items)
	}
}
