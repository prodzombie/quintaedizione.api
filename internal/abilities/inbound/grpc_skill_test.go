package inbound

import (
	"context"
	pb "github.com/prodzombie/quintaedizione.api/api/proto/abilities/v1"
	"github.com/prodzombie/quintaedizione.api/internal/abilities"
	"testing"
)

type skillRepo struct {
	abilities.Repository
	t *testing.T
}

func (r skillRepo) FindSkill(ctx context.Context, slug string) (*abilities.Detail, error) {
	if ctx != r.t.Context() || slug != "athletics" {
		r.t.Fatal("unexpected lookup", slug)
	}

	return &abilities.Detail{Slug: slug, Name: "Athletics", AbilityScore: &abilities.Reference{Slug: "str", Name: "STR"}}, nil
}

func TestGetSkillDetail(t *testing.T) {
	svc := abilities.NewService(skillRepo{t: t})
	handler := &GRPCHandler{service: svc}
	response, err := handler.GetSkill(t.Context(), &pb.GetSkillRequest{Slug: "athletics"})
	if err != nil {
		t.Fatal(err)
	}
	detail := response.GetSkill()
	if detail.GetSlug() != "athletics" || detail.GetName() != "Athletics" || detail.GetAbilityScore().GetSlug() != "str" || detail.GetAbilityScore().GetName() != "STR" {
		t.Fatalf("GetSkill returned %v", detail)
	}
}
