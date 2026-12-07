//go:build e2e

package e2e_test

import (
	"testing"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/monsters/v1"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestE2E_GRPCListMonstersContinuation(t *testing.T) {
	api.clearCollections(t)
	api.insertDocument(t, "monsters", "twin-b", bson.M{"slug": "twin-b", "name": "Twin"})

	api.insertDocument(t, "monsters", "twin-a", bson.M{"slug": "twin-a", "name": "Twin"})
	ctx, conn := newCatalogGRPCClient(t)
	client := pb.NewMonstersServiceClient(conn)

	request := &pb.ListMonstersRequest{PageSize: 1}
	first, err := client.ListMonsters(ctx, request)
	if err != nil {
		t.Fatal(err)
	}
	if len(first.GetItems()) != 1 || first.GetItems()[0].GetSlug() != "twin-a" || first.GetNextPageToken() == "" {
		t.Fatalf("first page = %v, want twin-a and a continuation token", first)
	}
	request.PageToken = first.GetNextPageToken()
	second, err := client.ListMonsters(ctx, request)
	if err != nil {
		t.Fatal(err)
	}
	if len(second.GetItems()) != 1 || second.GetItems()[0].GetSlug() != "twin-b" || second.GetNextPageToken() != "" {
		t.Fatalf("second page = %v, want twin-b and an empty token", second)
	}
}

func TestE2E_GRPCListMonsters(t *testing.T) {
	api.clearCollections(t)
	api.insertDocument(t, "monsters", "aboleth", bson.M{"slug": "aboleth", "name": "Aboleth"})
	api.insertDocument(t, "classes", "fighter", bson.M{"slug": "fighter", "name": "Fighter"})
	ctx, conn := newCatalogGRPCClient(t)
	response, err := pb.NewMonstersServiceClient(conn).ListMonsters(ctx, &pb.ListMonstersRequest{})
	if err != nil {
		t.Fatal(err)
	}
	items := response.GetItems()
	if len(items) != 1 || items[0].GetSlug() != "aboleth" || items[0].GetName() != "Aboleth" {
		t.Fatalf("ListMonsters = %v, want only Aboleth", items)
	}
}

func TestE2E_GRPCGetMonster(t *testing.T) {
	api.clearCollections(t)
	api.insertDocument(t, "monsters", "aboleth", bson.M{"slug": "aboleth", "name": "Aboleth", "size": "Large", "speed": bson.M{"swim": "40 ft."}})
	ctx, conn := newCatalogGRPCClient(t)
	response, err := pb.NewMonstersServiceClient(conn).GetMonster(ctx, &pb.GetMonsterRequest{Slug: "aboleth"})
	if err != nil {
		t.Fatal(err)
	}
	detail := response.GetMonster()
	if detail.GetSlug() != "aboleth" || detail.GetName() != "Aboleth" || detail.GetSize() != "Large" || detail.GetSwimSpeed() != "40 ft." {
		t.Fatalf("GetMonster = %v, want Aboleth with size %q", detail, "Large")
	}
}
