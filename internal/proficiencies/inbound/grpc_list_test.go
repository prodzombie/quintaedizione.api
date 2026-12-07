package inbound

import (
	"context"
	"net/url"
	"testing"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/proficiencies/v1"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
)

func TestListProficiencies(t *testing.T) {
	ctx := t.Context()
	handler := NewGRPCHandler(nil, func(got context.Context, size int32, token string, filters url.Values) ([]platformmongo.Summary, string, error) {
		if size != 2 || token != "first-token" || filters != nil {
			t.Fatalf("page reader received size %d, token %q, filters %v", size, token, filters)
		}
		if got != ctx {
			t.Fatal("list reader received a different context")
		}
		return []platformmongo.Summary{{Slug: "light-armor", Name: "Light Armor"}}, "next-token", nil
	})
	resp, err := handler.ListProficiencies(ctx, &pb.ListProficienciesRequest{PageSize: 2, PageToken: "first-token"})
	if err != nil {
		t.Fatal(err)
	}
	if resp.GetNextPageToken() != "next-token" {
		t.Fatalf("next page token = %q", resp.GetNextPageToken())
	}
	items := resp.GetItems()
	if len(items) != 1 || items[0].GetSlug() != "light-armor" || items[0].GetName() != "Light Armor" {
		t.Fatalf("ListProficiencies = %v, want Light Armor", items)
	}
}
