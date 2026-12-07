package inbound

import (
	"context"
	pb "github.com/prodzombie/quintaedizione.api/api/proto/abilities/v1"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
	"testing"
)

func TestListSkillsScope(t *testing.T) {
	handler := &GRPCHandler{listSkills: func(ctx context.Context) ([]platformmongo.Summary, error) {
		if ctx != t.Context() {
			t.Fatal("lost caller context")
		}
		return []platformmongo.Summary{{Slug: "athletics", Name: "Athletics"}}, nil
	}}
	response, err := handler.ListSkills(t.Context(), &pb.ListSkillsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	items := response.GetItems()
	if len(items) != 1 || items[0].GetSlug() != "athletics" || items[0].GetName() != "Athletics" {
		t.Fatalf("ListSkills returned %v", items)
	}
}
