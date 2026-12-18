package search

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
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

type SearchDocumentLoader interface {
	LoadSearchDocuments(ctx context.Context, edition, language string) ([]Entry, error)
}

var ErrInvalidPageToken = errors.New("invalid search document page token")

// Service keeps one immutable projection per language until the API restarts.
// Restart the API after importing catalog changes to rebuild its projections.
type Service struct {
	edition string
	loader  Loader

	mu         sync.Mutex
	snapshots  map[string]*Query
	documentMu sync.Mutex
	documents  map[string]documentProjection
}

type documentProjection struct {
	entries  []Entry
	revision string
}

func NewService(edition string, loader Loader) *Service {
	return &Service{edition: edition, loader: loader, snapshots: make(map[string]*Query), documents: make(map[string]documentProjection)}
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
	s.documentMu.Lock()
	defer s.documentMu.Unlock()
	projection, ok := s.documents[language]
	if !ok {
		var query *Query
		if documentLoader, ok := s.loader.(SearchDocumentLoader); ok {
			entries, err := documentLoader.LoadSearchDocuments(ctx, s.edition, language)
			if err != nil {
				return nil, "", "", err
			}
			query = NewForEdition(entries, language, s.edition)
		} else {
			var err error
			query, err = s.snapshot(ctx, language)
			if err != nil {
				return nil, "", "", err
			}
		}
		entries := make([]Entry, 0, len(query.entries))
		for _, item := range query.entries {
			entries = append(entries, item.entry)
		}
		var english []Entry
		var err error
		if documentLoader, ok := s.loader.(SearchDocumentLoader); ok {
			english, err = documentLoader.LoadSearchDocuments(ctx, s.edition, "en")
		} else {
			english, err = s.loader.Load(ctx, s.edition, "en")
		}
		if err != nil {
			return nil, "", "", err
		}
		aliases := make(map[entryIdentity]string, len(english))
		for _, entry := range english {
			if entry.Language == "en" && entry.Edition == s.edition {
				aliases[entryIdentity{entry.Type, entry.ID, entry.ClassSlug}] = entry.Name
			}
		}
		for i := range entries {
			entries[i].EnglishName = aliases[entryIdentity{entries[i].Type, entries[i].ID, entries[i].ClassSlug}]
		}
		data, err := json.Marshal(entries)
		if err != nil {
			return nil, "", "", fmt.Errorf("encode search document revision: %w", err)
		}
		revisionBytes := sha256.Sum256(data)
		projection = documentProjection{entries: entries, revision: fmt.Sprintf("%x", revisionBytes)}
		s.documents[language] = projection
	}
	entries, revision := projection.entries, projection.revision
	offset := 0
	if token != "" {
		decoded, err := base64.RawURLEncoding.DecodeString(token)
		if err != nil {
			return nil, "", "", ErrInvalidPageToken
		}
		parts := strings.SplitN(string(decoded), ":", 2)
		if len(parts) != 2 {
			return nil, "", "", ErrInvalidPageToken
		}
		if parts[0] != revision {
			return nil, "", "", ErrInvalidPageToken
		}
		offset, err = strconv.Atoi(parts[1])
		if err != nil || offset < 0 || offset > len(entries) {
			return nil, "", "", ErrInvalidPageToken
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
	return entries[offset:end:end], revision, next, nil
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
