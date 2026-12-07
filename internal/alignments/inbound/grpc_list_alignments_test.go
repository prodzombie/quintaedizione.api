package inbound

import (
	"context"
	"errors"
	pb "github.com/prodzombie/quintaedizione.api/api/proto/alignments/v1"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"testing"
)

func TestListAlignmentsScope(t *testing.T) {
	handler := &GRPCHandler{listAlignments: func(ctx context.Context) ([]platformmongo.Summary, error) {
		if ctx != t.Context() {
			t.Fatal("lost caller context")
		}
		return []platformmongo.Summary{{Slug: "lawful-good", Name: "Lawful Good"}}, nil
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
		handler := &GRPCHandler{listAlignments: func(context.Context) ([]platformmongo.Summary, error) { return nil, tt.err }}
		_, err := handler.ListAlignments(t.Context(), &pb.ListAlignmentsRequest{})
		if got := status.Code(err); got != tt.want {
			t.Errorf("when storage returns %v, got %v, want %v", tt.err, got, tt.want)
		}
	}
}
