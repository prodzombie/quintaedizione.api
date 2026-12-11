package inbound

import (
	"context"
	"errors"
	pb "github.com/prodzombie/quintaedizione.api/api/proto/abilities/v1"
	"github.com/prodzombie/quintaedizione.api/internal/abilities"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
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
	return &abilities.Detail{Slug: slug, Name: "STR", FullName: &fullName, Description: []string{"Physical power."}, Skills: &[]abilities.Reference{{Slug: "athletics", Name: "Athletics"}}}, nil
}

func TestGetAbilityScoreDetail(t *testing.T) {
	svc := abilities.NewService(abilityScoreRepo{t: t})
	handler := &GRPCHandler{service: svc}
	response, err := handler.GetAbilityScore(t.Context(), &pb.GetAbilityScoreRequest{Slug: "str"})
	if err != nil {
		t.Fatal(err)
	}
	detail := response.GetAbilityScore()
	if detail.GetSlug() != "str" || detail.GetName() != "STR" || detail.GetFullName() != "Strength" || len(detail.GetDescription()) != 1 || len(detail.GetSkills()) != 1 || detail.GetSkills()[0].GetSlug() != "athletics" {
		t.Fatalf("GetAbilityScore returned %v", detail)
	}
}

type abilityScoreErrorRepo struct {
	abilities.Repository
	err error
}

func (r abilityScoreErrorRepo) FindAbilityScore(context.Context, string) (*abilities.Detail, error) {
	return nil, r.err
}
func TestGetAbilityScoreReadStatus(t *testing.T) {
	for _, tt := range []struct {
		err  error
		want codes.Code
	}{
		{nil, codes.NotFound}, {context.Canceled, codes.Canceled}, {context.DeadlineExceeded, codes.DeadlineExceeded}, {errors.New("storage failed"), codes.Internal},
	} {
		handler := &GRPCHandler{service: abilities.NewService(abilityScoreErrorRepo{err: tt.err})}
		_, err := handler.GetAbilityScore(t.Context(), &pb.GetAbilityScoreRequest{Slug: "missing"})
		if got := status.Code(err); got != tt.want {
			t.Errorf("when storage returns %v, got %v, want %v", tt.err, got, tt.want)
		}
	}
}

func TestGetAbilityScoreRejectsInvalidSlug(t *testing.T) {
	handler := &GRPCHandler{service: abilities.NewService(abilityScoreErrorRepo{})}
	for _, req := range []*pb.GetAbilityScoreRequest{nil, {Slug: "bad.slug"}} {
		_, err := handler.GetAbilityScore(t.Context(), req)
		if status.Code(err) != codes.InvalidArgument {
			t.Errorf("GetAbilityScore(%v) returned %v, want InvalidArgument", req, err)
		}
	}
}
