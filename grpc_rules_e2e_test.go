//go:build e2e

package e2e_test

import (
	"testing"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/rules/v1"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestE2E_GRPCListRules(t *testing.T) {
	api.clearCollections(t)
	api.insertDocument(t, "rules", "the-order-of-combat", bson.M{"slug": "the-order-of-combat", "name": "The Order of Combat"})
	api.insertDocument(t, "classes", "fighter", bson.M{"slug": "fighter", "name": "Fighter"})
	ctx, conn := newCatalogGRPCClient(t)
	response, err := pb.NewRulesServiceClient(conn).ListRules(ctx, &pb.ListRulesRequest{})
	if err != nil {
		t.Fatal(err)
	}
	items := response.GetItems()
	if len(items) != 1 || items[0].GetSlug() != "the-order-of-combat" || items[0].GetName() != "The Order of Combat" {
		t.Fatalf("ListRules = %v, want only The Order of Combat", items)
	}
}

func TestE2E_GRPCGetRule(t *testing.T) {
	api.clearCollections(t)
	api.insertDocument(t, "rules", "the-order-of-combat", bson.M{"slug": "the-order-of-combat", "name": "The Order of Combat", "parent": bson.M{"slug": "combat", "name": "Combat"}})
	ctx, conn := newCatalogGRPCClient(t)
	response, err := pb.NewRulesServiceClient(conn).GetRule(ctx, &pb.GetRuleRequest{Slug: "the-order-of-combat"})
	if err != nil {
		t.Fatal(err)
	}
	detail := response.GetRule()
	if detail.GetSlug() != "the-order-of-combat" || detail.GetName() != "The Order of Combat" || detail.GetParentSlug() != "combat" {
		t.Fatalf("GetRule = %v, want The Order of Combat with parent_slug %q", detail, "combat")
	}
}
