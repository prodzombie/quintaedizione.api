package inbound

import (
	"context"
	"errors"
	pb "github.com/prodzombie/quintaedizione.api/api/proto/backgrounds/v1"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"testing"
)

func TestListBackgroundsScope(t *testing.T) {
	handler := &GRPCHandler{listBackgrounds: func(ctx context.Context) ([]platformmongo.Summary, error) {
		if ctx != t.Context() {
			t.Fatal("lost caller context")
		}
		return []platformmongo.Summary{{Slug: "acolyte", Name: "Acolyte"}}, nil
	}}
	response, err := handler.ListBackgrounds(t.Context(), &pb.ListBackgroundsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	items := response.GetItems()
	if len(items) != 1 || items[0].GetSlug() != "acolyte" || items[0].GetName() != "Acolyte" {
		t.Fatalf("ListBackgrounds returned %v", items)
	}
}

func TestListBackgroundsReadStatus(t *testing.T) {
	for _, tt := range []struct {
		err  error
		want codes.Code
	}{
		{context.Canceled, codes.Canceled}, {context.DeadlineExceeded, codes.DeadlineExceeded}, {errors.New("storage failed"), codes.Internal},
	} {
		handler := &GRPCHandler{listBackgrounds: func(context.Context) ([]platformmongo.Summary, error) { return nil, tt.err }}
		_, err := handler.ListBackgrounds(t.Context(), &pb.ListBackgroundsRequest{})
		if got := status.Code(err); got != tt.want {
			t.Errorf("when storage returns %v, got %v, want %v", tt.err, got, tt.want)
		}
	}
}
