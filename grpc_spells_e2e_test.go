//go:build e2e

package e2e_test

import (
	"testing"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/spells/v1"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestE2E_GRPCListSpellsContinuation(t *testing.T) {
	api.clearCollections(t)
	api.insertDocument(t, "spells", "twin-b", bson.M{"slug": "twin-b", "name": "Twin", "level": 0})
	api.insertDocument(t, "spells", "twin-a-decoy", bson.M{"slug": "twin-a-decoy", "name": "Twin", "level": 1})
	api.insertDocument(t, "spells", "twin-a", bson.M{"slug": "twin-a", "name": "Twin", "level": 0})
	ctx, conn := newCatalogGRPCClient(t)
	client := pb.NewSpellsServiceClient(conn)
	var cantrip int32
	request := &pb.ListSpellsRequest{PageSize: 1, Level: &cantrip}
	first, err := client.ListSpells(ctx, request)
	if err != nil {
		t.Fatal(err)
	}
	if len(first.GetItems()) != 1 || first.GetItems()[0].GetSlug() != "twin-a" || first.GetNextPageToken() == "" {
		t.Fatalf("first page = %v, want twin-a and a continuation token", first)
	}
	request.PageToken = first.GetNextPageToken()
	second, err := client.ListSpells(ctx, request)
	if err != nil {
		t.Fatal(err)
	}
	if len(second.GetItems()) != 1 || second.GetItems()[0].GetSlug() != "twin-b" || second.GetNextPageToken() != "" {
		t.Fatalf("second page = %v, want twin-b and an empty token", second)
	}
}

func TestE2E_GRPCListSpells(t *testing.T) {
	api.clearCollections(t)
	api.insertDocument(t, "spells", "acid-arrow", bson.M{"slug": "acid-arrow", "name": "Acid Arrow"})
	api.insertDocument(t, "classes", "fighter", bson.M{"slug": "fighter", "name": "Fighter"})
	ctx, conn := newCatalogGRPCClient(t)
	response, err := pb.NewSpellsServiceClient(conn).ListSpells(ctx, &pb.ListSpellsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	items := response.GetItems()
	if len(items) != 1 || items[0].GetSlug() != "acid-arrow" || items[0].GetName() != "Acid Arrow" {
		t.Fatalf("ListSpells = %v, want only Acid Arrow", items)
	}
}

func TestE2E_GRPCGetSpell(t *testing.T) {
	api.clearCollections(t)
	api.insertDocument(t, "spells", "acid-arrow", bson.M{"slug": "acid-arrow", "name": "Acid Arrow", "range": "90 feet", "school": bson.M{"slug": "evocation"}})
	ctx, conn := newCatalogGRPCClient(t)
	response, err := pb.NewSpellsServiceClient(conn).GetSpell(ctx, &pb.GetSpellRequest{Slug: "acid-arrow"})
	if err != nil {
		t.Fatal(err)
	}
	detail := response.GetSpell()
	if detail.GetSlug() != "acid-arrow" || detail.GetName() != "Acid Arrow" || detail.GetTargeting().GetRange() != "90 feet" || detail.GetSchool().GetSlug() != "evocation" {
		t.Fatalf("GetSpell = %v, want Acid Arrow with range %q", detail, "90 feet")
	}
}
