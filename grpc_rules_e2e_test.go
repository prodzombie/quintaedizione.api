//go:build e2e

package e2e_test

import (
	"testing"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/rules/v1"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestE2E_GRPCListRulesContinuation(t *testing.T) {
	api.clearCollections(t)
	api.insertDocument(t, "rules", "twin-b", bson.M{"slug": "twin-b", "name": "Twin"})

	api.insertDocument(t, "rules", "twin-a", bson.M{"slug": "twin-a", "name": "Twin"})
	ctx, conn := newCatalogGRPCClient(t)
	client := pb.NewRulesServiceClient(conn)

	request := &pb.ListRulesRequest{PageSize: 1}
	first, err := client.ListRules(ctx, request)
	if err != nil {
		t.Fatal(err)
	}
	if len(first.GetItems()) != 1 || first.GetItems()[0].GetSlug() != "twin-a" || first.GetNextPageToken() == "" {
		t.Fatalf("first page = %v, want twin-a and a continuation token", first)
	}
	request.PageToken = first.GetNextPageToken()
	second, err := client.ListRules(ctx, request)
	if err != nil {
		t.Fatal(err)
	}
	if len(second.GetItems()) != 1 || second.GetItems()[0].GetSlug() != "twin-b" || second.GetNextPageToken() != "" {
		t.Fatalf("second page = %v, want twin-b and an empty token", second)
	}
}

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
	if detail.GetSlug() != "the-order-of-combat" || detail.GetName() != "The Order of Combat" || detail.GetNavigation().GetParent().GetSlug() != "combat" {
		t.Fatalf("GetRule = %v, want The Order of Combat with parent_slug %q", detail, "combat")
	}
}
