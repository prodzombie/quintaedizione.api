package grpc

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/url"

	"github.com/prodzombie/quintaedizione.api/internal/cataloglanguage"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
	"github.com/prodzombie/quintaedizione.api/internal/shared"
)

// PageReader returns one page of scoped summaries and its continuation token.
type PageReader func(ctx context.Context, size int32, token string, filters url.Values) ([]platformmongo.Summary, string, error)

type pageCursor struct {
	Query    string                `json:"q"`
	Position platformmongo.Summary `json:"after"`
}

// NewPageReader binds continuations to a collection, edition, and its typed filters.
// The fetch function applies the predicate and (name, slug) order before limiting.
func NewPageReader(resource, edition string, fetch func(context.Context, shared.CursorListFilter, url.Values) ([]platformmongo.Summary, bool, error)) PageReader {
	return func(ctx context.Context, size int32, token string, args url.Values) ([]platformmongo.Summary, string, error) {
		limit, err := pageLimit(size)
		if err != nil {
			return nil, "", err
		}
		filter := shared.CursorListFilter{ListFilter: shared.ListFilter{Limit: limit, Sort: shared.SortAsc}}
		scopeKey := "v1:name,slug:asc\x00" + resource + "\x00" + edition + "\x00" + args.Encode()
		// Preserve continuation tokens issued before additional languages were supported.
		if lang := cataloglanguage.FromContext(ctx); lang != "en" {
			scopeKey += "\x00" + lang
		}
		scope := sha256.Sum256([]byte(scopeKey))
		query := base64.RawURLEncoding.EncodeToString(scope[:])
		if token != "" {
			var cursor pageCursor
			raw, err := base64.RawURLEncoding.DecodeString(token)
			if err != nil || json.Unmarshal(raw, &cursor) != nil || cursor.Position.Slug == "" || cursor.Query != query {
				return nil, "", shared.NewBadRequestError("invalid page_token for this query", nil)
			}
			filter.After = &shared.ListPosition{Name: cursor.Position.Name, ID: cursor.Position.Slug}
		}
		items, more, err := fetch(ctx, filter, args)
		if err != nil || !more {
			return items, "", err
		}
		// ListSummaries reads one extra record, so more implies a nonempty page.
		raw, _ := json.Marshal(pageCursor{Query: query, Position: items[len(items)-1]})
		return items, base64.RawURLEncoding.EncodeToString(raw), nil
	}
}

func pageLimit(size int32) (int, error) {
	if size < 0 {
		return 0, shared.NewBadRequestError("page_size must be nonnegative", nil)
	}
	if size == 0 {
		return shared.DefaultLimit, nil
	}
	return min(int(size), shared.MaxLimit), nil
}
