package inbound

import (
	"context"
	"testing"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/monsters/v1"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
)

func TestListMonsters(t *testing.T) {
	ctx := t.Context()
	handler := NewGRPCHandler(nil, func(got context.Context) ([]platformmongo.Summary, error) {
		if got != ctx {
			t.Fatal("list reader received a different context")
		}
		return []platformmongo.Summary{{Slug: "aboleth", Name: "Aboleth"}}, nil
	})
	resp, err := handler.ListMonsters(ctx, &pb.ListMonstersRequest{})
	if err != nil {
		t.Fatal(err)
	}
	items := resp.GetItems()
	if len(items) != 1 || items[0].GetSlug() != "aboleth" || items[0].GetName() != "Aboleth" {
		t.Fatalf("ListMonsters = %v, want Aboleth", items)
	}
}
