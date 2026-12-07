//go:build e2e

package e2e_test

import (
	"testing"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/proficiencies/v1"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestE2E_GRPCListProficiencies(t *testing.T) {
	api.clearCollections(t)
	api.insertDocument(t, "proficiencies", "light-armor", bson.M{"slug": "light-armor", "name": "Light Armor"})
	api.insertDocument(t, "classes", "fighter", bson.M{"slug": "fighter", "name": "Fighter"})
	ctx, conn := newCatalogGRPCClient(t)
	response, err := pb.NewProficienciesServiceClient(conn).ListProficiencies(ctx, &pb.ListProficienciesRequest{})
	if err != nil {
		t.Fatal(err)
	}
	items := response.GetItems()
	if len(items) != 1 || items[0].GetSlug() != "light-armor" || items[0].GetName() != "Light Armor" {
		t.Fatalf("ListProficiencies = %v, want only Light Armor", items)
	}
}

func TestE2E_GRPCGetProficiency(t *testing.T) {
	api.clearCollections(t)
	api.insertDocument(t, "proficiencies", "light-armor", bson.M{"slug": "light-armor", "name": "Light Armor", "reference": bson.M{"slug": "light-armor", "name": "Light Armor"}})
	ctx, conn := newCatalogGRPCClient(t)
	response, err := pb.NewProficienciesServiceClient(conn).GetProficiency(ctx, &pb.GetProficiencyRequest{Slug: "light-armor"})
	if err != nil {
		t.Fatal(err)
	}
	detail := response.GetProficiency()
	if detail.GetSlug() != "light-armor" || detail.GetName() != "Light Armor" || detail.GetReferenceSlug() != "light-armor" {
		t.Fatalf("GetProficiency = %v, want Light Armor with reference_slug %q", detail, "light-armor")
	}
}
