package alignments

import (
	"context"

	"github.com/prodzombie/quintaedizione.api/internal/shared"
)

type Repository interface {
	GetBySlug(ctx context.Context, slug string) (*Alignment, error)
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) GetAlignment(ctx context.Context, slug string) (*Alignment, error) {
	detail, err := s.repo.GetBySlug(ctx, slug)
	if err != nil {
		return nil, shared.NewInternalError(err)
	}
	if detail == nil {
		return nil, shared.NewNotFoundError("Alignment", slug)
	}
	return detail, nil
}
