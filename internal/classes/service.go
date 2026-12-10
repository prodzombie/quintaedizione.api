package classes

import (
	"context"
	"github.com/prodzombie/quintaedizione.api/internal/cataloglanguage"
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
	return &Service{
		repo:   repo,
		logger: logger,
	}
}

func (s *Service) ListClasses(ctx context.Context, filter ClassesListFilter) ([]Class, bool, error) {
	classes, hasMore, err := s.repo.List(ctx, filter)
	if err != nil {
		s.logger.Error("failed to list classes", "error", err)
		return nil, false, shared.NewInternalError(err)
	}

	return classes, hasMore, nil
}

func (s *Service) GetClass(ctx context.Context, id string) (*Class, error) {
	return s.getClass(ctx, id, cataloglanguage.FromContext(ctx))
}

func (s *Service) getClass(ctx context.Context, id, language string) (*Class, error) {
	class, err := s.repo.GetByID(ctx, id, language)
	if err != nil {
		s.logger.Error("failed to get class", "id", id, "error", err)
		return nil, shared.NewInternalError(err)
	}
	if class == nil {
		return nil, ErrClassNotFound(id)
	}
	return class, nil
}

func (s *Service) verifyClassExists(ctx context.Context, classID string) error {
	class, err := s.repo.GetByID(ctx, classID, cataloglanguage.FromContext(ctx))
	if err != nil {
		s.logger.Error("failed to verify class existence", "id", classID, "error", err)
		return shared.NewInternalError(err)
	}
	if class == nil {
		return ErrClassNotFound(classID)
	}
	return nil
}

func (s *Service) ListSubclasses(ctx context.Context, classID string, filter shared.CursorListFilter) ([]Subclass, bool, error) {
	if err := s.verifyClassExists(ctx, classID); err != nil {
		return nil, false, err
	}

	subclasses, hasMore, err := s.repo.ListSubclasses(ctx, classID, filter)
	if err != nil {
		s.logger.Error("failed to list subclasses", "classID", classID, "error", err)
		return nil, false, shared.NewInternalError(err)
	}

	return subclasses, hasMore, nil
}

func (s *Service) GetSubclass(ctx context.Context, classID, subclassID string) (*Subclass, error) {
	if err := s.verifyClassExists(ctx, classID); err != nil {
		return nil, err
	}

	subclass, err := s.repo.GetSubclassByID(ctx, classID, subclassID)
	if err != nil {
		s.logger.Error("failed to get subclass", "classID", classID, "subclassID", subclassID, "error", err)
		return nil, shared.NewInternalError(err)
	}
	if subclass == nil {
		return nil, ErrSubclassNotFound(subclassID)
	}
	return subclass, nil
}
