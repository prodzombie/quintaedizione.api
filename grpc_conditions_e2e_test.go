//go:build e2e

package e2e_test

import (
	"testing"

	conditionsv1 "github.com/prodzombie/quintaedizione.api/api/proto/conditions/v1"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestE2E_GRPCGetCondition(t *testing.T) {
	api.clearCollections(t)
	api.insertDocument(t, "conditions", "blinded", bson.M{
		"slug": "blinded", "name": "Blinded", "description": "Can't see.",
	})
	ctx, conn := newCatalogGRPCClient(t)
	response, err := conditionsv1.NewConditionsServiceClient(conn).GetCondition(ctx, &conditionsv1.GetConditionRequest{Slug: "blinded"})
	if err != nil {
		t.Fatal(err)
	}
	got := response.GetCondition()
	if got.GetSlug() != "blinded" || got.GetName() != "Blinded" || got.GetDescription() != "Can't see." {
		t.Fatalf("GetCondition returned %v", got)
	}
}

func TestE2E_GRPCListConditions(t *testing.T) {
	api.clearCollections(t)
	api.insertDocument(t, "conditions", "blinded", bson.M{"slug": "blinded", "name": "Blinded"})
	api.insertClass(t, "barbarian", "Barbarian", 12)
	ctx, conn := newCatalogGRPCClient(t)
	response, err := conditionsv1.NewConditionsServiceClient(conn).ListConditions(ctx, &conditionsv1.ListConditionsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	items := response.GetItems()
	if len(items) != 1 || items[0].GetSlug() != "blinded" || items[0].GetName() != "Blinded" {
		t.Fatalf("ListConditions returned %v", items)
	}
}
