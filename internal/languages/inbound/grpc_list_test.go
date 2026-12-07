package inbound

import (
	"context"
	"net/url"
	"testing"

	languagesv1 "github.com/prodzombie/quintaedizione.api/api/proto/languages/v1"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
)

func TestListLanguagesReturnsSummaries(t *testing.T) {
	ctx := t.Context()
	read := func(c context.Context, _ int32, _ string, _ url.Values) ([]platformmongo.Summary, string, error) {
		if c != ctx {
			t.Fatal("list lost the caller's context")
		}
		return []platformmongo.Summary{{Slug: "common", Name: "Common"}}, "", nil
	}
	handler := NewGRPCHandler(nil, read)
	response, err := handler.ListLanguages(ctx, &languagesv1.ListLanguagesRequest{})
	if err != nil {
		t.Fatal(err)
	}
	items := response.GetItems()
	if len(items) != 1 || items[0].GetSlug() != "common" || items[0].GetName() != "Common" {
		t.Fatalf("unexpected summaries: %v", items)
	}
}
