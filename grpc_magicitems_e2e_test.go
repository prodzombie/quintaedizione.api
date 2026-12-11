//go:build e2e

package e2e_test

import (
	"testing"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/magicitems/v1"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestE2E_GRPCListMagicItemsContinuation(t *testing.T) {
	api.clearCollections(t)
	api.insertDocument(t, "magic-items", "twin-b", bson.M{"slug": "twin-b", "name": "Twin"})

	api.insertDocument(t, "magic-items", "twin-a", bson.M{"slug": "twin-a", "name": "Twin"})
	ctx, conn := newCatalogGRPCClient(t)
	client := pb.NewMagicItemsServiceClient(conn)

	request := &pb.ListMagicItemsRequest{PageSize: 1}
	first, err := client.ListMagicItems(ctx, request)
	if err != nil {
		t.Fatal(err)
	}
	if len(first.GetItems()) != 1 || first.GetItems()[0].GetSlug() != "twin-a" || first.GetNextPageToken() == "" {
		t.Fatalf("first page = %v, want twin-a and a continuation token", first)
	}
	request.PageToken = first.GetNextPageToken()
	second, err := client.ListMagicItems(ctx, request)
	if err != nil {
		t.Fatal(err)
	}
	if len(second.GetItems()) != 1 || second.GetItems()[0].GetSlug() != "twin-b" || second.GetNextPageToken() != "" {
		t.Fatalf("second page = %v, want twin-b and an empty token", second)
	}
}

func TestE2E_GRPCListMagicItems(t *testing.T) {
	api.clearCollections(t)
	api.insertDocument(t, "magic-items", "adamantine-armor", bson.M{"slug": "adamantine-armor", "name": "Adamantine Armor"})
	api.insertDocument(t, "classes", "fighter", bson.M{"slug": "fighter", "name": "Fighter"})
	ctx, conn := newCatalogGRPCClient(t)
	response, err := pb.NewMagicItemsServiceClient(conn).ListMagicItems(ctx, &pb.ListMagicItemsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	items := response.GetItems()
	if len(items) != 1 || items[0].GetSlug() != "adamantine-armor" || items[0].GetName() != "Adamantine Armor" {
		t.Fatalf("ListMagicItems = %v, want only Adamantine Armor", items)
	}
}

func TestE2E_GRPCGetMagicItem(t *testing.T) {
	api.clearCollections(t)
	api.insertDocument(t, "magic-items", "adamantine-armor", bson.M{"slug": "adamantine-armor", "name": "Adamantine Armor", "rarity": bson.M{"name": "Uncommon"}})
	ctx, conn := newCatalogGRPCClient(t)
	response, err := pb.NewMagicItemsServiceClient(conn).GetMagicItem(ctx, &pb.GetMagicItemRequest{Slug: "adamantine-armor"})
	if err != nil {
		t.Fatal(err)
	}
	detail := response.GetMagicItem()
	if detail.GetSlug() != "adamantine-armor" || detail.GetName() != "Adamantine Armor" || detail.GetRarity().GetName() != "Uncommon" {
		t.Fatalf("GetMagicItem = %v, want Adamantine Armor with rarity_name %q", detail, "Uncommon")
	}
}
