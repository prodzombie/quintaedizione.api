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

func TestE2E_GRPCListAbilityScores(t *testing.T) {
	api.clearCollections(t)
	api.insertDocument(t, "ability-scores", "str", bson.M{"slug": "str", "name": "STR"})
	api.insertDocument(t, "skills", "unrelated", bson.M{"slug": "unrelated", "name": "Unrelated"})
	ctx, conn := newCatalogGRPCClient(t)
	response, err := pb.NewAbilitiesServiceClient(conn).ListAbilityScores(ctx, &pb.ListAbilityScoresRequest{})
	if err != nil {
		t.Fatal(err)
	}
	items := response.GetItems()
	if len(items) != 1 || items[0].GetSlug() != "str" || items[0].GetName() != "STR" {
		t.Fatalf("ListAbilityScores returned %v, want STR", items)
	}
}

func TestE2E_GRPCListSkills(t *testing.T) {
	api.clearCollections(t)
	api.insertDocument(t, "skills", "athletics", bson.M{"slug": "athletics", "name": "Athletics"})
	api.insertDocument(t, "ability-scores", "unrelated", bson.M{"slug": "unrelated", "name": "Unrelated"})
	ctx, conn := newCatalogGRPCClient(t)
	response, err := pb.NewAbilitiesServiceClient(conn).ListSkills(ctx, &pb.ListSkillsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	items := response.GetItems()
	if len(items) != 1 || items[0].GetSlug() != "athletics" || items[0].GetName() != "Athletics" {
		t.Fatalf("ListSkills returned %v, want Athletics", items)
	}
}

func TestE2E_GRPCSkillDetail(t *testing.T) {
	api.clearCollections(t)
	api.insertDocument(t, "skills", "athletics", bson.M{"slug": "athletics", "name": "Athletics", "ability_score": bson.M{"slug": "str", "name": "STR"}})
	ctx, conn := newCatalogGRPCClient(t)
	response, err := pb.NewAbilitiesServiceClient(conn).GetSkill(ctx, &pb.GetSkillRequest{Slug: "athletics"})
	if err != nil {
		t.Fatal(err)
	}
	skill := response.GetSkill()
	if skill.GetName() != "Athletics" || skill.GetAbilityScore().GetSlug() != "str" {
		t.Fatalf("GetSkill returned %v", skill)
	}
}

func TestE2E_GRPCListAbilityScoresPagination(t *testing.T) {
	api.clearCollections(t)
	for _, slug := range []string{"zulu", "alpha"} {
		api.insertDocument(t, "ability-scores", slug, bson.M{"slug": slug, "name": "Same"})
	}
	ctx, conn := newCatalogGRPCClient(t)
	client := pb.NewAbilitiesServiceClient(conn)
	checkCatalogPages(t, func(token string) (*pb.ListAbilityScoresResponse, error) {
		return client.ListAbilityScores(ctx, &pb.ListAbilityScoresRequest{PageSize: 1, PageToken: token})
	})
}

func TestE2E_GRPCListSkillsPagination(t *testing.T) {
	api.clearCollections(t)
	for _, slug := range []string{"zulu", "alpha"} {
		api.insertDocument(t, "skills", slug, bson.M{"slug": slug, "name": "Same"})
	}
	ctx, conn := newCatalogGRPCClient(t)
	client := pb.NewAbilitiesServiceClient(conn)
	checkCatalogPages(t, func(token string) (*pb.ListSkillsResponse, error) {
		return client.ListSkills(ctx, &pb.ListSkillsRequest{PageSize: 1, PageToken: token})
	})
}
