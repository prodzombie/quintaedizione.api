//go:build e2e

package e2e_test

import (
	pb "github.com/prodzombie/quintaedizione.api/api/proto/ancestry/v1"
	"go.mongodb.org/mongo-driver/v2/bson"
	"testing"
)

func TestE2E_GRPCSpeciesDetail(t *testing.T) {
	api.clearCollections(t)
	api.insertDocument(t, "species", "dragonborn", bson.M{"slug": "dragonborn", "name": "Dragonborn", "speed": 30})
	ctx, conn := newCatalogGRPCClient(t)
	response, err := pb.NewAncestryServiceClient(conn).GetSpecies(ctx, &pb.GetSpeciesRequest{Slug: "dragonborn"})
	if err != nil {
		t.Fatal(err)
	}
	detail := response.GetSpecies()
	if detail.GetSlug() != "dragonborn" || detail.GetName() != "Dragonborn" || detail.GetSpeed() != 30 {
		t.Fatalf("GetSpecies returned %v", detail)
	}
}

func TestE2E_GRPCListSpecies(t *testing.T) {
	api.clearCollections(t)
	api.insertDocument(t, "species", "dragonborn", bson.M{"slug": "dragonborn", "name": "Dragonborn"})
	api.insertDocument(t, "races", "unrelated", bson.M{"slug": "unrelated", "name": "Unrelated"})
	ctx, conn := newCatalogGRPCClient(t)
	response, err := pb.NewAncestryServiceClient(conn).ListSpecies(ctx, &pb.ListSpeciesRequest{})
	if err != nil {
		t.Fatal(err)
	}
	items := response.GetItems()
	if len(items) != 1 || items[0].GetSlug() != "dragonborn" || items[0].GetName() != "Dragonborn" {
		t.Fatalf("ListSpecies returned %v, want Dragonborn", items)
	}
}
