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
