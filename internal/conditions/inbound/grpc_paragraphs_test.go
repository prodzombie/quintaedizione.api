package inbound

import (
	"context"
	"slices"
	"testing"

	conditionsv1 "github.com/prodzombie/quintaedizione.api/api/proto/conditions/v1"
	"github.com/prodzombie/quintaedizione.api/internal/conditions"
)

func TestGetConditionPreservesLegacyParagraphs(t *testing.T) {
	paragraphs := []string{
		"- A blinded creature can't see and automatically fails any ability check that requires sight.",
		"- Attack rolls against the creature have advantage, and the creature's attack rolls have disadvantage.",
	}
	service := detailFunc(func(context.Context, string) (*conditions.Condition, error) {
		return &conditions.Condition{Paragraphs: paragraphs}, nil
	})
	response, err := NewGRPCHandler(service, nil).GetCondition(t.Context(), &conditionsv1.GetConditionRequest{Slug: "blinded"})
	if err != nil {
		t.Fatal(err)
	}
	if got := response.GetCondition().GetDescriptionParagraphs(); !slices.Equal(got, paragraphs) {
		t.Fatalf("paragraphs = %v, want %v", got, paragraphs)
	}
}
