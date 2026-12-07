package inbound

import (
	"context"
	pb "github.com/prodzombie/quintaedizione.api/api/proto/ancestry/v1"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
	"testing"
)

func TestListRacesScope(t *testing.T) {
	handler := &GRPCHandler{listRaces: func(ctx context.Context) ([]platformmongo.Summary, error) {
		if ctx != t.Context() {
			t.Fatal("lost caller context")
		}
		return []platformmongo.Summary{{Slug: "dwarf", Name: "Dwarf"}}, nil
	}}
	response, err := handler.ListRaces(t.Context(), &pb.ListRacesRequest{})
	if err != nil {
		t.Fatal(err)
	}
	items := response.GetItems()
	if len(items) != 1 || items[0].GetSlug() != "dwarf" || items[0].GetName() != "Dwarf" {
		t.Fatalf("ListRaces returned %v", items)
	}
}
