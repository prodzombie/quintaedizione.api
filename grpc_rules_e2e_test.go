//go:build e2e

package e2e_test

import (
	"testing"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/rules/v1"
	"go.mongodb.org/mongo-driver/v2/bson"
)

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
