package inbound

import (
	"context"
	"errors"
	pb "github.com/prodzombie/quintaedizione.api/api/proto/ancestry/v1"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"testing"
)

func TestListRacesScope(t *testing.T) {
	handler := &GRPCHandler{listRaces: func(ctx context.Context) ([]platformmongo.Summary, error) {
		if ctx != t.Context() {
			t.Fatal("lost caller context")
		}
		return []platformmongo.Summary{{Slug: "dwarf", Name: "Dwarf"}}, nil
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
		handler := &GRPCHandler{listRaces: func(context.Context) ([]platformmongo.Summary, error) { return nil, tt.err }}
		_, err := handler.ListRaces(t.Context(), &pb.ListRacesRequest{})
		if got := status.Code(err); got != tt.want {
			t.Errorf("when storage returns %v, got %v, want %v", tt.err, got, tt.want)
		}
	}
}
