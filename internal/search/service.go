package search

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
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

func (s *Service) Refresh() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.snapshots = make(map[string]*Query)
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
	english, err := s.loader.Load(ctx, s.edition, "en")
	if err != nil {
		return nil, "", "", err
	}
	aliases := make(map[entryIdentity]string, len(english))
	for _, entry := range english {
		if entry.Language != "en" || entry.Edition != s.edition {
			continue
		}
		aliases[entryIdentity{entry.Type, entry.ID, entry.ClassSlug}] = entry.Name
	}
	for i := range entries {
		entries[i].EnglishName = aliases[entryIdentity{entries[i].Type, entries[i].ID, entries[i].ClassSlug}]
	}
	revision := hex.EncodeToString(hash.Sum(nil))
	offset := 0
	if token != "" {
		decoded, err := base64.RawURLEncoding.DecodeString(token)
		if err != nil {
			return nil, "", "", fmt.Errorf("invalid search document page token")
		}
		parts := strings.SplitN(string(decoded), ":", 2)
		if len(parts) != 2 {
			return nil, "", "", fmt.Errorf("invalid search document page token")
		}
		if parts[0] != revision {
			return nil, "", "", fmt.Errorf("search document page token belongs to a different catalog revision")
		}
		offset, err = strconv.Atoi(parts[1])
		if err != nil || offset < 0 || offset > len(entries) {
			return nil, "", "", fmt.Errorf("invalid search document page token")
		}
	}
	size := int(pageSize)
	if size <= 0 {
		size = 20
	}
	if size > 100 {
		size = 100
	}
	end := offset + size
	if end > len(entries) {
		end = len(entries)
	}
	next := ""
	if end < len(entries) {
		next = base64.RawURLEncoding.EncodeToString([]byte(fmt.Sprintf("%s:%d", revision, end)))
	}
	return entries[offset:end], revision, next, nil
}

type entryIdentity struct{ kind, slug, parent string }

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
