package inbound

import (
	"context"
	"errors"
	"net/url"
	"testing"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/abilities/v1"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestListSkillsScope(t *testing.T) {
	handler := &GRPCHandler{listSkills: func(ctx context.Context, size int32, token string, filters url.Values) ([]platformmongo.Summary, string, error) {
		if ctx != t.Context() || size != 0 || token != "" || filters != nil {
			t.Fatal("lost caller context")
		}
		return []platformmongo.Summary{{Slug: "athletics", Name: "Athletics"}}, "", nil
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
		handler := &GRPCHandler{listSkills: func(context.Context, int32, string, url.Values) ([]platformmongo.Summary, string, error) {
			return nil, "", tt.err
		}}
		_, err := handler.ListSkills(t.Context(), &pb.ListSkillsRequest{})
		if got := status.Code(err); got != tt.want {
			t.Errorf("when storage returns %v, got %v, want %v", tt.err, got, tt.want)
		}
	}
}

func TestListSkillsForwardsPage(t *testing.T) {
	read := func(ctx context.Context, size int32, token string, filters url.Values) ([]platformmongo.Summary, string, error) {
		if ctx != t.Context() || size != 2 || token != "first" || filters != nil {
			t.Fatalf("unexpected page query: size=%d token=%q filters=%v", size, token, filters)
		}
		return []platformmongo.Summary{{Slug: "second", Name: "Second"}}, "next", nil
	}
	handler := &GRPCHandler{listSkills: read}
	response, err := handler.ListSkills(t.Context(), &pb.ListSkillsRequest{PageSize: 2, PageToken: "first"})
	if err != nil {
		t.Fatal(err)
	}
	if len(response.GetItems()) != 1 || response.GetItems()[0].GetSlug() != "second" || response.GetNextPageToken() != "next" {
		t.Fatalf("ListSkills returned %v", response)
	}
}
