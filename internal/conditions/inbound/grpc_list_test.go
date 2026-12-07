package inbound

import (
	"context"
	"net/url"
	"testing"

	conditionsv1 "github.com/prodzombie/quintaedizione.api/api/proto/conditions/v1"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
)

func TestListConditionsReturnsSummaries(t *testing.T) {
	ctx := t.Context()
	read := func(c context.Context, _ int32, _ string, _ url.Values) ([]platformmongo.Summary, string, error) {
		if c != ctx {
			t.Fatal("list lost the caller's context")
		}
		return []platformmongo.Summary{{Slug: "blinded", Name: "Blinded"}}, "", nil
	}
	handler := NewGRPCHandler(nil, read)
	response, err := handler.ListConditions(ctx, &conditionsv1.ListConditionsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	items := response.GetItems()
	if len(items) != 1 || items[0].GetSlug() != "blinded" || items[0].GetName() != "Blinded" {
		t.Fatalf("unexpected summaries: %v", items)
	}
}
