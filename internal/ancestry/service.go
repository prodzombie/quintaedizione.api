package ancestry

import (
	"context"

	"github.com/prodzombie/quintaedizione.api/internal/shared"
)

type Repository interface {
	Find(ctx context.Context, slug string) (*Parent, error)
	FindChildren(ctx context.Context, slugs []string) (map[string]Child, error)
}

type Service struct {
	repo    Repository
	edition string
}

func NewService(repo Repository, edition string) *Service {
	return &Service{repo: repo, edition: edition}
}

func (s *Service) GetRace(ctx context.Context, slug string) (*Parent, error) {
	if s.edition != "5e" {
		return nil, shared.NewNotFoundError("Race", slug)
	}
	return s.get(ctx, slug, "Race")
}

func (s *Service) GetSpecies(ctx context.Context, slug string) (*Parent, error) {
	if s.edition != "5.5e" {
		return nil, shared.NewNotFoundError("Species", slug)
	}
	return s.get(ctx, slug, "Species")
}

func (s *Service) get(ctx context.Context, slug, label string) (*Parent, error) {
	detail, err := s.repo.Find(ctx, slug)
	if err != nil {
		return nil, shared.NewInternalError(err)
	}
	if detail == nil {
		return nil, shared.NewNotFoundError(label, slug)
	}
	refs := detail.Subraces
	if detail.Subspecies != nil {
		refs = detail.Subspecies
	}
	if refs == nil || len(*refs) == 0 {
		return detail, nil
	}

	slugs := make([]string, 0, len(*refs))
	for _, ref := range *refs {
		slugs = append(slugs, ref.Slug)
	}
	children, err := s.repo.FindChildren(ctx, slugs)
	if err != nil {
		return nil, shared.NewInternalError(err)
	}
	for i := range *refs {
		ref := &(*refs)[i]
		if child, ok := children[ref.Slug]; ok {
			ref.Detail = &child
		}
	}
	return detail, nil
}
