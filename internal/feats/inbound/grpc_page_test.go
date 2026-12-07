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

func TestListFeatsPassesPageTokens(t *testing.T) {
	read := func(_ context.Context, _ int32, token string, _ url.Values) ([]platformmongo.Summary, string, error) {
		if token != "previous" {
			t.Fatalf("page token = %q, want previous", token)
		}
		return nil, "next", nil
	}
	response, err := NewGRPCHandler(nil, read).ListFeats(t.Context(), &featsv1.ListFeatsRequest{PageToken: "previous"})
	if err != nil {
		t.Fatal(err)
	}
	if response.GetNextPageToken() != "next" {
		t.Fatalf("next page token = %q, want next", response.GetNextPageToken())
	}
}
