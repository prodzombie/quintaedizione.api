package grpc

import (
	"context"
	"net/url"

	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
)

// PageReader returns one page of scoped summaries and its continuation token.
type PageReader func(ctx context.Context, size int32, token string, filters url.Values) ([]platformmongo.Summary, string, error)
