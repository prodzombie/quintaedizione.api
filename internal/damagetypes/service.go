package damagetypes

import (
	"context"

	"github.com/prodzombie/quintaedizione.api/internal/shared"
)

type Repository interface {
	GetBySlug(ctx context.Context, slug string) (*DamageType, error)
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) GetDamageType(ctx context.Context, slug string) (*DamageType, error) {
	detail, err := s.repo.GetBySlug(ctx, slug)
	if err != nil {
		return nil, shared.NewInternalError(err)
	}
	if detail == nil {
		return nil, shared.NewNotFoundError("Damage type", slug)
	}
	return detail, nil
}
