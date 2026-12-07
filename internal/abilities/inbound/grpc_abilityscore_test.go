package inbound

import (
	"context"
	pb "github.com/prodzombie/quintaedizione.api/api/proto/abilities/v1"
	"github.com/prodzombie/quintaedizione.api/internal/abilities"
	"testing"
)

type abilityScoreRepo struct {
	abilities.Repository
	t *testing.T
}

func (r abilityScoreRepo) FindAbilityScore(ctx context.Context, slug string) (*abilities.Detail, error) {
	if ctx != r.t.Context() || slug != "str" {
		r.t.Fatal("unexpected lookup", slug)
	}
	fullName := "Strength"
	return &abilities.Detail{Slug: slug, Name: "STR", FullName: &fullName}, nil
}

func TestGetAbilityScoreDetail(t *testing.T) {
	svc := abilities.NewService(abilityScoreRepo{t: t})
	handler := &GRPCHandler{service: svc}
	response, err := handler.GetAbilityScore(t.Context(), &pb.GetAbilityScoreRequest{Slug: "str"})
	if err != nil {
		t.Fatal(err)
	}
	detail := response.GetAbilityScore()
	if detail.GetSlug() != "str" || detail.GetName() != "STR" || detail.GetFullName() != "Strength" {
		t.Fatalf("GetAbilityScore returned %v", detail)
	}
}
