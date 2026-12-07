package inbound

import (
	"context"
	"testing"

	featsv1 "github.com/prodzombie/quintaedizione.api/api/proto/feats/v1"
	"github.com/prodzombie/quintaedizione.api/internal/feats"
)

type detailFunc func(context.Context, string) (*feats.Feat, error)

func (f detailFunc) Get(ctx context.Context, slug string) (*feats.Feat, error) { return f(ctx, slug) }

func TestGetFeatReturnsDetails(t *testing.T) {
	ctx := t.Context()
	service := detailFunc(func(c context.Context, slug string) (*feats.Feat, error) {
		if c != ctx || slug != "alert" {
			t.Fatalf("lookup received context %v, slug %q", c, slug)
		}
		field := "origin"
		return &feats.Feat{Slug: "alert", Name: "Alert", Type: &field}, nil
	})
	handler := NewGRPCHandler(service, nil)
	response, err := handler.GetFeat(ctx, &featsv1.GetFeatRequest{Slug: "alert"})
	if err != nil {
		t.Fatal(err)
	}
	got := response.GetFeat()
	if got.GetSlug() != "alert" || got.GetName() != "Alert" || got.GetType() != "origin" {
		t.Fatalf("unexpected details: %v", got)
	}
}
