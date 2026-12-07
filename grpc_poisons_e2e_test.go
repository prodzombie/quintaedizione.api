//go:build e2e

package e2e_test

import (
	"testing"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/poisons/v1"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestE2E_GRPCListPoisons(t *testing.T) {
	api.clearCollections(t)
	api.insertDocument(t, "poisons", "assassins-blood", bson.M{"slug": "assassins-blood", "name": "Assassin's Blood"})
	api.insertDocument(t, "classes", "fighter", bson.M{"slug": "fighter", "name": "Fighter"})
	ctx, conn := newCatalogGRPCClient(t)
	response, err := pb.NewPoisonsServiceClient(conn).ListPoisons(ctx, &pb.ListPoisonsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	items := response.GetItems()
	if len(items) != 1 || items[0].GetSlug() != "assassins-blood" || items[0].GetName() != "Assassin's Blood" {
		t.Fatalf("ListPoisons = %v, want only Assassin's Blood", items)
	}
}

func TestE2E_GRPCGetPoison(t *testing.T) {
	api.clearCollections(t)
	api.insertDocument(t, "poisons", "assassins-blood", bson.M{"slug": "assassins-blood", "name": "Assassin's Blood", "type": "ingested"})
	ctx, conn := newCatalogGRPCClient(t)
	response, err := pb.NewPoisonsServiceClient(conn).GetPoison(ctx, &pb.GetPoisonRequest{Slug: "assassins-blood"})
	if err != nil {
		t.Fatal(err)
	}
	detail := response.GetPoison()
	if detail.GetSlug() != "assassins-blood" || detail.GetName() != "Assassin's Blood" || detail.GetType() != "ingested" {
		t.Fatalf("GetPoison = %v, want Assassin's Blood with type %q", detail, "ingested")
	}
}
