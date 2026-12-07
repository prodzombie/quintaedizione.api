package inbound

import (
	"context"
	"testing"

	equipmentv1 "github.com/prodzombie/quintaedizione.api/api/proto/equipment/v1"
	"github.com/prodzombie/quintaedizione.api/internal/equipment"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestGetEquipmentReadsStoredCost(t *testing.T) {
	raw, err := bson.Marshal(bson.M{"slug": "club", "name": "Club", "cost": bson.M{"quantity": 1, "unit": "sp"}})
	if err != nil {
		t.Fatal(err)
	}
	var stored equipment.Equipment
	if err := bson.Unmarshal(raw, &stored); err != nil {
		t.Fatal(err)
	}
	service := detailFunc(func(context.Context, string) (*equipment.Equipment, error) { return &stored, nil })
	response, err := NewGRPCHandler(service, nil).GetEquipment(t.Context(), &equipmentv1.GetEquipmentRequest{Slug: "club"})
	if err != nil {
		t.Fatal(err)
	}
	if cost := response.GetEquipment().GetCost(); cost.GetQuantity() != 1 || cost.GetUnit() != "sp" {
		t.Fatalf("cost = %v, want 1 sp", cost)
	}
}
