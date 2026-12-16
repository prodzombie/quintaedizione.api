package search

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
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

func (s *Service) ListSearchDocuments(ctx context.Context, token string, pageSize int32) ([]Entry, string, string, error) {
	if token != "" {
		return nil, "", "", fmt.Errorf("invalid search document page token")
	}
	language := cataloglanguage.FromContext(ctx)
	query, err := s.snapshot(ctx, language)
	if err != nil {
		return nil, "", "", err
	}
	entries := make([]Entry, 0, len(query.entries))
	hash := sha256.New()
	for _, item := range query.entries {
		entries = append(entries, item.entry)
		_, _ = fmt.Fprintf(hash, "%s\x00%s\x00%s\x00", item.entry.Type, item.entry.ID, item.entry.Name)
	}
	return entries, hex.EncodeToString(hash.Sum(nil)), "", nil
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
