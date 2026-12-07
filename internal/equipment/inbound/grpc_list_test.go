package inbound

import (
	"context"
	"testing"

	equipmentv1 "github.com/prodzombie/quintaedizione.api/api/proto/equipment/v1"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
)

func TestListEquipmentReturnsSummaries(t *testing.T) {
	ctx := t.Context()
	read := func(c context.Context) ([]platformmongo.Summary, error) {
		if c != ctx {
			t.Fatal("list lost the caller's context")
		}
		return []platformmongo.Summary{{Slug: "backpack", Name: "Backpack"}}, nil
	}
	handler := NewGRPCHandler(nil, read)
	response, err := handler.ListEquipment(ctx, &equipmentv1.ListEquipmentRequest{})
	if err != nil {
		t.Fatal(err)
	}
	items := response.GetItems()
	if len(items) != 1 || items[0].GetSlug() != "backpack" || items[0].GetName() != "Backpack" {
		t.Fatalf("unexpected summaries: %v", items)
	}
}
