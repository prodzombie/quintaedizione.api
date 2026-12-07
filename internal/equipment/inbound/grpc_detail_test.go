package inbound

import (
	"context"
	"testing"

	equipmentv1 "github.com/prodzombie/quintaedizione.api/api/proto/equipment/v1"
	"github.com/prodzombie/quintaedizione.api/internal/equipment"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type detailFunc func(context.Context, string) (*equipment.Equipment, error)

func (f detailFunc) GetDetail(ctx context.Context, slug string) (*equipment.Equipment, error) {
	return f(ctx, slug)
}

func TestGetEquipmentReturnsDetails(t *testing.T) {
	ctx := t.Context()
	service := detailFunc(func(c context.Context, slug string) (*equipment.Equipment, error) {
		if c != ctx || slug != "backpack" {
			t.Fatalf("lookup received context %v, slug %q", c, slug)
		}

		return &equipment.Equipment{"slug": "backpack", "name": "Backpack", "cost": bson.M{"quantity": 2, "unit": "gp"}}, nil
	})
	handler := NewGRPCHandler(service, nil)
	response, err := handler.GetEquipment(ctx, &equipmentv1.GetEquipmentRequest{Slug: "backpack"})
	if err != nil {
		t.Fatal(err)
	}
	got := response.GetEquipment()
	if got.GetSlug() != "backpack" || got.GetName() != "Backpack" || got.GetCost().GetUnit() != "gp" || got.GetCost().GetQuantity() != 2 {
		t.Fatalf("unexpected details: %v", got)
	}
}
