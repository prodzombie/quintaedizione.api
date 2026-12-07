package inbound

import (
	"context"
	"testing"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/rules/v1"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
)

func TestListRules(t *testing.T) {
	ctx := t.Context()
	handler := NewGRPCHandler(nil, func(got context.Context) ([]platformmongo.Summary, error) {
		if got != ctx {
			t.Fatal("list reader received a different context")
		}
		return []platformmongo.Summary{{Slug: "the-order-of-combat", Name: "The Order of Combat"}}, nil
	})
	resp, err := handler.ListRules(ctx, &pb.ListRulesRequest{})
	if err != nil {
		t.Fatal(err)
	}
	items := resp.GetItems()
	if len(items) != 1 || items[0].GetSlug() != "the-order-of-combat" || items[0].GetName() != "The Order of Combat" {
		t.Fatalf("ListRules = %v, want The Order of Combat", items)
	}
}
