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

func TestListSkillsScope(t *testing.T) {
	handler := &GRPCHandler{listSkills: func(ctx context.Context) ([]platformmongo.Summary, error) {
		if ctx != t.Context() {
			t.Fatal("lost caller context")
		}
		return []platformmongo.Summary{{Slug: "athletics", Name: "Athletics"}}, nil
	}}
	response, err := handler.ListSkills(t.Context(), &pb.ListSkillsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	items := response.GetItems()
	if len(items) != 1 || items[0].GetSlug() != "athletics" || items[0].GetName() != "Athletics" {
		t.Fatalf("ListSkills returned %v", items)
	}
}

func TestListSkillsReadStatus(t *testing.T) {
	for _, tt := range []struct {
		err  error
		want codes.Code
	}{
		{context.Canceled, codes.Canceled}, {context.DeadlineExceeded, codes.DeadlineExceeded}, {errors.New("storage failed"), codes.Internal},
	} {
		handler := &GRPCHandler{listSkills: func(context.Context) ([]platformmongo.Summary, error) { return nil, tt.err }}
		_, err := handler.ListSkills(t.Context(), &pb.ListSkillsRequest{})
		if got := status.Code(err); got != tt.want {
			t.Errorf("when storage returns %v, got %v, want %v", tt.err, got, tt.want)
		}
	}
}
