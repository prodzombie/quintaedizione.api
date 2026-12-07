package grpc

import (
	"context"
	"net/url"

	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
	"github.com/prodzombie/quintaedizione.api/internal/shared"
)

// PageReader returns one page of scoped summaries and its continuation token.
type PageReader func(ctx context.Context, size int32, token string, filters url.Values) ([]platformmongo.Summary, string, error)

func pageLimit(size int32) (int, error) {
	if size < 0 {
		return 0, shared.NewBadRequestError("page_size must be nonnegative", nil)
	}
	if size == 0 {
		return shared.DefaultLimit, nil
	}
	return min(int(size), shared.MaxLimit), nil
}
