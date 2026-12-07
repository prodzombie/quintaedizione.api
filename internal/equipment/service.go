package equipment

import (
	"context"
	"io"
	"log/slog"

	"github.com/prodzombie/quintaedizione.api/internal/shared"
)

type Service struct {
	repo   Repository
	logger *slog.Logger
}

func NewService(repo Repository, logger *slog.Logger) *Service {
	if logger == nil {
		logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	return &Service{repo: repo, logger: logger}
}

func (s *Service) GetDetail(ctx context.Context, slug string) (*Equipment, error) {
	detail, err := s.repo.GetByID(ctx, slug)
	if err != nil {
		s.logger.Error("failed to get equipment", "slug", slug, "error", err)
		return nil, shared.NewInternalError(err)
	}
	if detail == nil {
		return nil, shared.NewNotFoundError("Equipment", slug)
	}
	return detail, nil
}
