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
	if got.GetSlug() != "acid" || got.GetName() != "Acid" || len(got.GetDescription()) != 1 || got.GetDescription()[0] != "Corrosive liquids, digestive enzymes" {
		t.Fatalf("GetDamageType returned %v", got)
	}
}

func TestE2E_GRPCListDamageTypes(t *testing.T) {
	api.clearCollections(t)
	api.insertDocument(t, "damage-types", "acid", bson.M{"slug": "acid", "name": "Acid"})
	api.insertClass(t, "barbarian", "Barbarian", 12)
	ctx, conn := newCatalogGRPCClient(t)
	response, err := damagetypesv1.NewDamageTypesServiceClient(conn).ListDamageTypes(ctx, &damagetypesv1.ListDamageTypesRequest{})
	if err != nil {
		t.Fatal(err)
	}
	items := response.GetItems()
	if len(items) != 1 || items[0].GetSlug() != "acid" || items[0].GetName() != "Acid" {
		t.Fatalf("ListDamageTypes returned %v", items)
	}
}

func TestE2E_GRPCListDamageTypesContinuesAcrossEqualNames(t *testing.T) {
	api.clearCollections(t)
	for _, slug := range []string{"beta", "alpha"} {
		api.insertDocument(t, "damage-types", slug, bson.M{"slug": slug, "name": "Same"})
	}
	ctx, conn := newCatalogGRPCClient(t)
	client := damagetypesv1.NewDamageTypesServiceClient(conn)
	first, err := client.ListDamageTypes(ctx, &damagetypesv1.ListDamageTypesRequest{PageSize: 1})
	if err != nil {
		t.Fatal(err)
	}
	if len(first.GetItems()) != 1 || first.GetItems()[0].GetSlug() != "alpha" || first.GetNextPageToken() == "" {
		t.Fatalf("first page = %v, want alpha and a continuation token", first)
	}
	second, err := client.ListDamageTypes(ctx, &damagetypesv1.ListDamageTypesRequest{PageSize: 1, PageToken: first.GetNextPageToken()})
	if err != nil {
		t.Fatal(err)
	}
	if len(second.GetItems()) != 1 || second.GetItems()[0].GetSlug() != "beta" || second.GetNextPageToken() != "" {
		t.Fatalf("second page = %v, want beta and no continuation token", second)
	}
}
