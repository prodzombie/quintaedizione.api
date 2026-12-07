//go:build e2e

package e2e_test

import (
	"testing"

	damagetypesv1 "github.com/prodzombie/quintaedizione.api/api/proto/damagetypes/v1"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestE2E_GRPCGetDamageType(t *testing.T) {
	api.clearCollections(t)
	api.insertDocument(t, "damage-types", "acid", bson.M{
		"slug": "acid", "name": "Acid", "description": "Corrosive liquids, digestive enzymes",
	})
	ctx, conn := newCatalogGRPCClient(t)
	response, err := damagetypesv1.NewDamageTypesServiceClient(conn).GetDamageType(ctx, &damagetypesv1.GetDamageTypeRequest{Slug: "acid"})
	if err != nil {
		t.Fatal(err)
	}
	got := response.GetDamageType()
	if got.GetSlug() != "acid" || got.GetName() != "Acid" || got.GetDescription() != "Corrosive liquids, digestive enzymes" {
		t.Fatalf("GetDamageType returned %v", got)
	}
}
