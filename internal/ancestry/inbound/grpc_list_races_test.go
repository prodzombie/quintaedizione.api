package inbound

import (
	"context"
	"errors"
	"net/url"
	"testing"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/ancestry/v1"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestListRacesScope(t *testing.T) {
	handler := &GRPCHandler{listRaces: func(ctx context.Context, size int32, token string, filters url.Values) ([]platformmongo.Summary, string, error) {
		if ctx != t.Context() || size != 0 || token != "" || filters != nil {
			t.Fatal("lost caller context")
		}
		return []platformmongo.Summary{{Slug: "dwarf", Name: "Dwarf"}}, "", nil
	}}
	response, err := handler.ListRaces(t.Context(), &pb.ListRacesRequest{})
	if err != nil {
		t.Fatal(err)
	}
	items := response.GetItems()
	if len(items) != 1 || items[0].GetSlug() != "dwarf" || items[0].GetName() != "Dwarf" {
		t.Fatalf("ListRaces returned %v", items)
	}
}

func TestListRacesReadStatus(t *testing.T) {
	for _, tt := range []struct {
		err  error
		want codes.Code
	}{
		{context.Canceled, codes.Canceled}, {context.DeadlineExceeded, codes.DeadlineExceeded}, {errors.New("storage failed"), codes.Internal},
	} {
		handler := &GRPCHandler{listRaces: func(context.Context, int32, string, url.Values) ([]platformmongo.Summary, string, error) {
			return nil, "", tt.err
		}}
		_, err := handler.ListRaces(t.Context(), &pb.ListRacesRequest{})
		if got := status.Code(err); got != tt.want {
			t.Errorf("when storage returns %v, got %v, want %v", tt.err, got, tt.want)
		}
	}
}

func TestListRacesForwardsPage(t *testing.T) {
	read := func(ctx context.Context, size int32, token string, filters url.Values) ([]platformmongo.Summary, string, error) {
		if ctx != t.Context() || size != 2 || token != "first" || filters != nil {
			t.Fatalf("unexpected page query: size=%d token=%q filters=%v", size, token, filters)
		}
		return []platformmongo.Summary{{Slug: "second", Name: "Second"}}, "next", nil
	}
	handler := &GRPCHandler{listRaces: read}
	response, err := handler.ListRaces(t.Context(), &pb.ListRacesRequest{PageSize: 2, PageToken: "first"})
	if err != nil {
		t.Fatal(err)
	}
	if len(response.GetItems()) != 1 || response.GetItems()[0].GetSlug() != "second" || response.GetNextPageToken() != "next" {
		t.Fatalf("ListRaces returned %v", response)
	}
}
