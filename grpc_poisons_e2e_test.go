//go:build e2e

package e2e_test

import (
	"testing"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/poisons/v1"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestE2E_GRPCListPoisonsContinuation(t *testing.T) {
	api.clearCollections(t)
	api.insertDocument(t, "poisons", "twin-b", bson.M{"slug": "twin-b", "name": "Twin"})

	api.insertDocument(t, "poisons", "twin-a", bson.M{"slug": "twin-a", "name": "Twin"})
	ctx, conn := newCatalogGRPCClient(t)
	client := pb.NewPoisonsServiceClient(conn)

	request := &pb.ListPoisonsRequest{PageSize: 1}
	first, err := client.ListPoisons(ctx, request)
	if err != nil {
		t.Fatal(err)
	}
	if len(first.GetItems()) != 1 || first.GetItems()[0].GetSlug() != "twin-a" || first.GetNextPageToken() == "" {
		t.Fatalf("first page = %v, want twin-a and a continuation token", first)
	}
	request.PageToken = first.GetNextPageToken()
	second, err := client.ListPoisons(ctx, request)
	if err != nil {
		t.Fatal(err)
	}
	if len(second.GetItems()) != 1 || second.GetItems()[0].GetSlug() != "twin-b" || second.GetNextPageToken() != "" {
		t.Fatalf("second page = %v, want twin-b and an empty token", second)
	}
}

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
