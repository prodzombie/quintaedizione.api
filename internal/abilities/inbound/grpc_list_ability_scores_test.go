package inbound

import (
	"context"
	pb "github.com/prodzombie/quintaedizione.api/api/proto/abilities/v1"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
	"testing"
)

func TestListAbilityScoresScope(t *testing.T) {
	handler := &GRPCHandler{listAbilityScores: func(ctx context.Context) ([]platformmongo.Summary, error) {
		if ctx != t.Context() {
			t.Fatal("lost caller context")
		}
		return []platformmongo.Summary{{Slug: "str", Name: "STR"}}, nil
	}}
	response, err := handler.ListAbilityScores(t.Context(), &pb.ListAbilityScoresRequest{})
	if err != nil {
		t.Fatal(err)
	}
	items := response.GetItems()
	if len(items) != 1 || items[0].GetSlug() != "str" || items[0].GetName() != "STR" {
		t.Fatalf("ListAbilityScores returned %v", items)
	}
}
