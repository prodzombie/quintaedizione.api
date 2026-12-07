package inbound

import (
	"context"
	"errors"
	"net/url"
	"testing"

	languagesv1 "github.com/prodzombie/quintaedizione.api/api/proto/languages/v1"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestListLanguagesReportsReaderFailure(t *testing.T) {
	read := func(context.Context, int32, string, url.Values) ([]platformmongo.Summary, string, error) {
		return nil, "", errors.New("read failed")
	}
	_, err := NewGRPCHandler(nil, read).ListLanguages(t.Context(), &languagesv1.ListLanguagesRequest{})
	if status.Code(err) != codes.Internal {
		t.Fatalf("got %v, want Internal", err)
	}
}
