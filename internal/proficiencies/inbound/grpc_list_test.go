package inbound

import (
	"context"
	"testing"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/proficiencies/v1"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
)

func TestListProficiencies(t *testing.T) {
	ctx := t.Context()
	handler := NewGRPCHandler(nil, func(got context.Context) ([]platformmongo.Summary, error) {
		if got != ctx {
			t.Fatal("list reader received a different context")
		}
		return []platformmongo.Summary{{Slug: "light-armor", Name: "Light Armor"}}, nil
	})
	resp, err := handler.ListProficiencies(ctx, &pb.ListProficienciesRequest{})
	if err != nil {
		t.Fatal(err)
	}
	items := resp.GetItems()
	if len(items) != 1 || items[0].GetSlug() != "light-armor" || items[0].GetName() != "Light Armor" {
		t.Fatalf("ListProficiencies = %v, want Light Armor", items)
	}
}
