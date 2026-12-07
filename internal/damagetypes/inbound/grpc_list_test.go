package inbound

import (
	"context"
	"net/url"
	"testing"

	damagetypesv1 "github.com/prodzombie/quintaedizione.api/api/proto/damagetypes/v1"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
)

func TestListDamageTypesReturnsSummaries(t *testing.T) {
	ctx := t.Context()
	read := func(c context.Context, _ int32, _ string, _ url.Values) ([]platformmongo.Summary, string, error) {
		if c != ctx {
			t.Fatal("list lost the caller's context")
		}
		return []platformmongo.Summary{{Slug: "acid", Name: "Acid"}}, "", nil
	}
	handler := NewGRPCHandler(nil, read)
	response, err := handler.ListDamageTypes(ctx, &damagetypesv1.ListDamageTypesRequest{})
	if err != nil {
		t.Fatal(err)
	}
	items := response.GetItems()
	if len(items) != 1 || items[0].GetSlug() != "acid" || items[0].GetName() != "Acid" {
		t.Fatalf("unexpected summaries: %v", items)
	}
}
