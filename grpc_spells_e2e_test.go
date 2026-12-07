//go:build e2e

package e2e_test

import (
	"testing"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/spells/v1"
	"go.mongodb.org/mongo-driver/v2/bson"
)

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
	if detail.GetSlug() != "acid-arrow" || detail.GetName() != "Acid Arrow" || detail.GetRange() != "90 feet" || detail.GetSchoolSlug() != "evocation" {
		t.Fatalf("GetSpell = %v, want Acid Arrow with range %q", detail, "90 feet")
	}
}
