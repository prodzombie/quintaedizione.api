package abilities

import (
	"context"

	"github.com/prodzombie/quintaedizione.api/internal/shared"
)

type Repository interface {
	FindAbilityScore(ctx context.Context, slug string) (*Detail, error)
	FindSkill(ctx context.Context, slug string) (*Detail, error)
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) GetAbilityScore(ctx context.Context, slug string) (*Detail, error) {
	detail, err := s.repo.FindAbilityScore(ctx, slug)
	return detailResult(detail, err, "Ability score", slug)
}

func (s *Service) GetSkill(ctx context.Context, slug string) (*Detail, error) {
	detail, err := s.repo.FindSkill(ctx, slug)
	return detailResult(detail, err, "Skill", slug)
}

func detailResult(detail *Detail, err error, resource, slug string) (*Detail, error) {
	if err != nil {
		return nil, shared.NewInternalError(err)
	}
	if detail == nil {
		return nil, shared.NewNotFoundError(resource, slug)
	}
	return detail, nil
}
