//go:build e2e

package e2e_test

import (
	"testing"

	equipmentv1 "github.com/prodzombie/quintaedizione.api/api/proto/equipment/v1"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestE2E_GRPCGetEquipment(t *testing.T) {
	api.clearCollections(t)
	api.insertDocument(t, "equipment", "backpack", bson.M{
		"slug": "backpack", "name": "Backpack", "cost": bson.M{"quantity": 2, "unit": "gp"},
	})
	ctx, conn := newCatalogGRPCClient(t)
	response, err := equipmentv1.NewEquipmentServiceClient(conn).GetEquipment(ctx, &equipmentv1.GetEquipmentRequest{Slug: "backpack"})
	if err != nil {
		t.Fatal(err)
	}
	got := response.GetEquipment()
	if got.GetSlug() != "backpack" || got.GetName() != "Backpack" || got.GetCost().GetUnit() != "gp" || got.GetCost().GetQuantity() != 2 {
		t.Fatalf("GetEquipment returned %v", got)
	}
}

func TestE2E_GRPCListEquipment(t *testing.T) {
	api.clearCollections(t)
	api.insertDocument(t, "equipment", "backpack", bson.M{"slug": "backpack", "name": "Backpack"})
	api.insertClass(t, "barbarian", "Barbarian", 12)
	ctx, conn := newCatalogGRPCClient(t)
	response, err := equipmentv1.NewEquipmentServiceClient(conn).ListEquipment(ctx, &equipmentv1.ListEquipmentRequest{})
	if err != nil {
		t.Fatal(err)
	}
	items := response.GetItems()
	if len(items) != 1 || items[0].GetSlug() != "backpack" || items[0].GetName() != "Backpack" {
		t.Fatalf("ListEquipment returned %v", items)
	}
}

func TestE2E_GRPCListEquipmentContinuesAcrossEqualNames(t *testing.T) {
	api.clearCollections(t)
	for _, slug := range []string{"beta", "alpha"} {
		api.insertDocument(t, "equipment", slug, bson.M{"slug": slug, "name": "Same"})
	}
	ctx, conn := newCatalogGRPCClient(t)
	client := equipmentv1.NewEquipmentServiceClient(conn)
	first, err := client.ListEquipment(ctx, &equipmentv1.ListEquipmentRequest{PageSize: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(first.GetItems()) != 1 || first.GetItems()[0].GetSlug() != "alpha" || first.GetNextPageToken() == "" {
		t.Fatalf("first page = %v, want alpha and a continuation token", first)
	}
	second, err := client.ListEquipment(ctx, &equipmentv1.ListEquipmentRequest{PageSize: 1, PageToken: first.GetNextPageToken()})
	if err != nil {
		t.Fatal(err)
	}
	if len(second.GetItems()) != 1 || second.GetItems()[0].GetSlug() != "beta" || second.GetNextPageToken() != "" {
		t.Fatalf("second page = %v, want beta and no continuation token", second)
	}
}
