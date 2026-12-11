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

type skillRepo struct {
	abilities.Repository
	t *testing.T
}

func (r skillRepo) FindSkill(ctx context.Context, slug string) (*abilities.Detail, error) {
	if ctx != r.t.Context() || slug != "athletics" {
		r.t.Fatal("unexpected lookup", slug)
	}

	return &abilities.Detail{Slug: slug, Name: "Athletics", Description: []string{"Physical exertion."}, AbilityScore: &abilities.Reference{Slug: "str", Name: "STR"}}, nil
}

func TestGetSkillDetail(t *testing.T) {
	svc := abilities.NewService(skillRepo{t: t})
	handler := &GRPCHandler{service: svc}
	response, err := handler.GetSkill(t.Context(), &pb.GetSkillRequest{Slug: "athletics"})
	if err != nil {
		t.Fatal(err)
	}
	detail := response.GetSkill()
	if len(detail.GetDescription()) != 1 || detail.GetDescription()[0] != "Physical exertion." || detail.GetSlug() != "athletics" || detail.GetName() != "Athletics" || detail.GetAbilityScore().GetSlug() != "str" || detail.GetAbilityScore().GetName() != "STR" {
		t.Fatalf("GetSkill returned %v", detail)
	}
}

type skillErrorRepo struct {
	abilities.Repository
	err error
}

func (r skillErrorRepo) FindSkill(context.Context, string) (*abilities.Detail, error) {
	return nil, r.err
}
func TestGetSkillReadStatus(t *testing.T) {
	for _, tt := range []struct {
		err  error
		want codes.Code
	}{
		{nil, codes.NotFound}, {context.Canceled, codes.Canceled}, {context.DeadlineExceeded, codes.DeadlineExceeded}, {errors.New("storage failed"), codes.Internal},
	} {
		handler := &GRPCHandler{service: abilities.NewService(skillErrorRepo{err: tt.err})}
		_, err := handler.GetSkill(t.Context(), &pb.GetSkillRequest{Slug: "missing"})
		if got := status.Code(err); got != tt.want {
			t.Errorf("when storage returns %v, got %v, want %v", tt.err, got, tt.want)
		}
	}
}

func TestGetSkillRejectsInvalidSlug(t *testing.T) {
	handler := &GRPCHandler{service: abilities.NewService(skillErrorRepo{})}
	for _, req := range []*pb.GetSkillRequest{nil, {Slug: "bad.slug"}} {
		_, err := handler.GetSkill(t.Context(), req)
		if status.Code(err) != codes.InvalidArgument {
			t.Errorf("GetSkill(%v) returned %v, want InvalidArgument", req, err)
		}
	}
}
