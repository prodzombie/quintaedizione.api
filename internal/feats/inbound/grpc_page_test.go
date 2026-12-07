package inbound

import (
	"context"
	"net/url"
	"testing"

	featsv1 "github.com/prodzombie/quintaedizione.api/api/proto/feats/v1"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
)

func TestListFeatsForwardsPageSize(t *testing.T) {
	read := func(_ context.Context, size int32, _ string, values url.Values) ([]platformmongo.Summary, string, error) {
		if size != 3 {
			t.Fatalf("page size = %d, want 3", size)
		}
		if len(values) != 0 {
			t.Fatalf("unexpected filters %v", values)
		}
		return nil, "", nil
	}
	_, err := NewGRPCHandler(nil, read).ListFeats(t.Context(), &featsv1.ListFeatsRequest{PageSize: 3})
	if err != nil {
		t.Fatal(err)
	}
}
