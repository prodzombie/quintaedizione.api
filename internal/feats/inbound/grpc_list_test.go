package inbound

import (
	"context"
	"net/url"
	"testing"

	featsv1 "github.com/prodzombie/quintaedizione.api/api/proto/feats/v1"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
)

func TestListFeatsReturnsSummaries(t *testing.T) {
	ctx := t.Context()
	read := func(c context.Context, _ int32, _ string, _ url.Values) ([]platformmongo.Summary, string, error) {
		if c != ctx {
			t.Fatal("list lost the caller's context")
		}
		return []platformmongo.Summary{{Slug: "alert", Name: "Alert"}}, "", nil
	}
	handler := NewGRPCHandler(nil, read)
	response, err := handler.ListFeats(ctx, &featsv1.ListFeatsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	items := response.GetItems()
	if len(items) != 1 || items[0].GetSlug() != "alert" || items[0].GetName() != "Alert" {
		t.Fatalf("unexpected summaries: %v", items)
	}
}
