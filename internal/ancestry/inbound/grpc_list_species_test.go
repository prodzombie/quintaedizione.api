package inbound

import (
	"context"
	pb "github.com/prodzombie/quintaedizione.api/api/proto/ancestry/v1"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
	"testing"
)

func TestListSpeciesScope(t *testing.T) {
	handler := &GRPCHandler{listSpecies: func(ctx context.Context) ([]platformmongo.Summary, error) {
		if ctx != t.Context() {
			t.Fatal("lost caller context")
		}
		return []platformmongo.Summary{{Slug: "dragonborn", Name: "Dragonborn"}}, nil
	}}
	response, err := handler.ListSpecies(t.Context(), &pb.ListSpeciesRequest{})
	if err != nil {
		t.Fatal(err)
	}
	items := response.GetItems()
	if len(items) != 1 || items[0].GetSlug() != "dragonborn" || items[0].GetName() != "Dragonborn" {
		t.Fatalf("ListSpecies returned %v", items)
	}
}
