package inbound

import (
	"context"
	"errors"
	pb "github.com/prodzombie/quintaedizione.api/api/proto/abilities/v1"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"testing"
)

func TestListAbilityScoresScope(t *testing.T) {
	handler := &GRPCHandler{listAbilityScores: func(ctx context.Context) ([]platformmongo.Summary, error) {
		if ctx != t.Context() {
			t.Fatal("lost caller context")
		}
		return []platformmongo.Summary{{Slug: "str", Name: "STR"}}, nil
	}}
	response, err := handler.ListAbilityScores(t.Context(), &pb.ListAbilityScoresRequest{})
	if err != nil {
		t.Fatal(err)
	}
	items := response.GetItems()
	if len(items) != 1 || items[0].GetSlug() != "str" || items[0].GetName() != "STR" {
		t.Fatalf("ListAbilityScores returned %v", items)
	}
}

func TestListAbilityScoresReadStatus(t *testing.T) {
	for _, tt := range []struct {
		err  error
		want codes.Code
	}{
		{context.Canceled, codes.Canceled}, {context.DeadlineExceeded, codes.DeadlineExceeded}, {errors.New("storage failed"), codes.Internal},
	} {
		handler := &GRPCHandler{listAbilityScores: func(context.Context) ([]platformmongo.Summary, error) { return nil, tt.err }}
		_, err := handler.ListAbilityScores(t.Context(), &pb.ListAbilityScoresRequest{})
		if got := status.Code(err); got != tt.want {
			t.Errorf("when storage returns %v, got %v, want %v", tt.err, got, tt.want)
		}
	}
}
