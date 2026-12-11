package search

import (
	"context"
	"sync"
	"unicode/utf8"

	"github.com/prodzombie/quintaedizione.api/internal/cataloglanguage"
)

type Loader interface {
	Load(ctx context.Context, edition, language string) ([]Entry, error)
}

// Service keeps one immutable projection per language until the API restarts.
// Restart the API after importing catalog changes to rebuild its projections.
type Service struct {
	edition string
	loader  Loader

	mu        sync.Mutex
	snapshots map[string]*Query
}

func NewService(edition string, loader Loader) *Service {
	return &Service{edition: edition, loader: loader, snapshots: make(map[string]*Query)}
}

func (s *Service) Find(ctx context.Context, fragment string) ([]Result, error) {
	if utf8.RuneCountInString(fragment) < MinimumFragmentCodePoints {
		return []Result{}, nil
	}
	language := cataloglanguage.FromContext(ctx)
	query, err := s.snapshot(ctx, language)
	if err != nil {
		return nil, err
	}
	return query.Find(fragment), nil
}

func (s *Service) snapshot(ctx context.Context, language string) (*Query, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if query, ok := s.snapshots[language]; ok {
		return query, nil
	}
	entries, err := s.loader.Load(ctx, s.edition, language)
	if err != nil {
		return nil, err
	}
	query := NewForEdition(entries, language, s.edition)
	s.snapshots[language] = query
	return query, nil
}
