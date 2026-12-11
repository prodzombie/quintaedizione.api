package inbound

import (
	"context"
	"testing"

	conditionsv1 "github.com/prodzombie/quintaedizione.api/api/proto/conditions/v1"
	"github.com/prodzombie/quintaedizione.api/internal/conditions"
)

type detailFunc func(context.Context, string) (*conditions.Condition, error)

func (f detailFunc) GetCondition(ctx context.Context, slug string) (*conditions.Condition, error) {
	return f(ctx, slug)
}

func TestGetConditionReturnsDetails(t *testing.T) {
	ctx := t.Context()
	service := detailFunc(func(c context.Context, slug string) (*conditions.Condition, error) {
		if c != ctx || slug != "blinded" {
			t.Fatalf("lookup received context %v, slug %q", c, slug)
		}
		field := "Can't see."
		return &conditions.Condition{Slug: "blinded", Name: "Blinded", Description: []string{field}}, nil
	})
	handler := NewGRPCHandler(service, nil)
	response, err := handler.GetCondition(ctx, &conditionsv1.GetConditionRequest{Slug: "blinded"})
	if err != nil {
		t.Fatal(err)
	}
	got := response.GetCondition()
	if got.GetSlug() != "blinded" || got.GetName() != "Blinded" || len(got.GetDescription()) != 1 || got.GetDescription()[0] != "Can't see." {
		t.Fatalf("unexpected details: %v", got)
	}
}
