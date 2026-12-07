package inbound

import (
	"context"
	"errors"
	"net/url"
	"testing"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/alignments/v1"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestListAlignmentsScope(t *testing.T) {
	handler := &GRPCHandler{listAlignments: func(ctx context.Context, size int32, token string, filters url.Values) ([]platformmongo.Summary, string, error) {
		if ctx != t.Context() || size != 0 || token != "" || filters != nil {
			t.Fatal("lost caller context")
		}
		return []platformmongo.Summary{{Slug: "lawful-good", Name: "Lawful Good"}}, "", nil
	}}
	response, err := handler.ListAlignments(t.Context(), &pb.ListAlignmentsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	items := response.GetItems()
	if len(items) != 1 || items[0].GetSlug() != "lawful-good" || items[0].GetName() != "Lawful Good" {
		t.Fatalf("ListAlignments returned %v", items)
	}
}

func TestListAlignmentsReadStatus(t *testing.T) {
	for _, tt := range []struct {
		err  error
		want codes.Code
	}{
		{context.Canceled, codes.Canceled}, {context.DeadlineExceeded, codes.DeadlineExceeded}, {errors.New("storage failed"), codes.Internal},
	} {
		handler := &GRPCHandler{listAlignments: func(context.Context, int32, string, url.Values) ([]platformmongo.Summary, string, error) {
			return nil, "", tt.err
		}}
		_, err := handler.ListAlignments(t.Context(), &pb.ListAlignmentsRequest{})
		if got := status.Code(err); got != tt.want {
			t.Errorf("when storage returns %v, got %v, want %v", tt.err, got, tt.want)
		}
	}
}

func TestListAlignmentsForwardsPage(t *testing.T) {
	read := func(ctx context.Context, size int32, token string, filters url.Values) ([]platformmongo.Summary, string, error) {
		if ctx != t.Context() || size != 2 || token != "first" || filters != nil {
			t.Fatalf("unexpected page query: size=%d token=%q filters=%v", size, token, filters)
		}
		return []platformmongo.Summary{{Slug: "second", Name: "Second"}}, "next", nil
	}
	handler := &GRPCHandler{listAlignments: read}
	response, err := handler.ListAlignments(t.Context(), &pb.ListAlignmentsRequest{PageSize: 2, PageToken: "first"})
	if err != nil {
		t.Fatal(err)
	}
	if len(response.GetItems()) != 1 || response.GetItems()[0].GetSlug() != "second" || response.GetNextPageToken() != "next" {
		t.Fatalf("ListAlignments returned %v", response)
	}
}
