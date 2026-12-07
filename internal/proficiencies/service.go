package proficiencies

import (
	"context"

	"github.com/prodzombie/quintaedizione.api/internal/shared"
)

type Repository interface {
	Find(ctx context.Context, slug string) (*Proficiency, error)
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Get(ctx context.Context, slug string) (*Proficiency, error) {
	detail, err := s.repo.Find(ctx, slug)
	if err != nil {
		return nil, shared.NewInternalError(err)
	}
	if detail == nil {
		return nil, shared.NewNotFoundError("Proficiency", slug)
	}
	return detail, nil
}
