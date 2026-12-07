//go:build e2e

package e2e_test

import (
	pb "github.com/prodzombie/quintaedizione.api/api/proto/abilities/v1"
	"go.mongodb.org/mongo-driver/v2/bson"
	"testing"
)

func TestE2E_GRPCAbilityScoreDetail(t *testing.T) {
	api.clearCollections(t)
	api.insertDocument(t, "ability-scores", "str", bson.M{"slug": "str", "name": "STR", "full_name": "Strength"})
	ctx, conn := newCatalogGRPCClient(t)
	response, err := pb.NewAbilitiesServiceClient(conn).GetAbilityScore(ctx, &pb.GetAbilityScoreRequest{Slug: "str"})
	if err != nil {
		t.Fatal(err)
	}
	detail := response.GetAbilityScore()
	if detail.GetSlug() != "str" || detail.GetName() != "STR" || detail.GetFullName() != "Strength" {
		t.Fatalf("GetAbilityScore returned %v", detail)
	}
}
