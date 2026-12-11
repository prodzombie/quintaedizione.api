//go:build e2e

package e2e_test

import (
	"testing"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/proficiencies/v1"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestE2E_GRPCListProficienciesContinuation(t *testing.T) {
	api.clearCollections(t)
	api.insertDocument(t, "proficiencies", "twin-b", bson.M{"slug": "twin-b", "name": "Twin"})

	api.insertDocument(t, "proficiencies", "twin-a", bson.M{"slug": "twin-a", "name": "Twin"})
	ctx, conn := newCatalogGRPCClient(t)
	client := pb.NewProficienciesServiceClient(conn)

	request := &pb.ListProficienciesRequest{PageSize: 1}
	first, err := client.ListProficiencies(ctx, request)
	if err != nil {
		t.Fatal(err)
	}
	if len(first.GetItems()) != 1 || first.GetItems()[0].GetSlug() != "twin-a" || first.GetNextPageToken() == "" {
		t.Fatalf("first page = %v, want twin-a and a continuation token", first)
	}
	request.PageToken = first.GetNextPageToken()
	second, err := client.ListProficiencies(ctx, request)
	if err != nil {
		t.Fatal(err)
	}
	if len(second.GetItems()) != 1 || second.GetItems()[0].GetSlug() != "twin-b" || second.GetNextPageToken() != "" {
		t.Fatalf("second page = %v, want twin-b and an empty token", second)
	}
}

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
	if detail.GetSlug() != "light-armor" || detail.GetName() != "Light Armor" || detail.GetSubject().GetReference().GetSlug() != "light-armor" {
		t.Fatalf("GetProficiency = %v, want Light Armor with reference_slug %q", detail, "light-armor")
	}
}
