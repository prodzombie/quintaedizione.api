package inbound

import (
	"context"
	"slices"
	"testing"

	damagetypesv1 "github.com/prodzombie/quintaedizione.api/api/proto/damagetypes/v1"
	"github.com/prodzombie/quintaedizione.api/internal/damagetypes"
)

func TestGetDamageTypePreservesLegacyParagraphs(t *testing.T) {
	paragraphs := []string{
		"The corrosive spray of a black dragon's breath and the dissolving enzymes secreted by a black pudding deal acid damage.",
	}
	service := detailFunc(func(context.Context, string) (*damagetypes.DamageType, error) {
		return &damagetypes.DamageType{Paragraphs: paragraphs}, nil
	})
	response, err := NewGRPCHandler(service, nil).GetDamageType(t.Context(), &damagetypesv1.GetDamageTypeRequest{Slug: "acid"})
	if err != nil {
		t.Fatal(err)
	}
	if got := response.GetDamageType().GetDescriptionParagraphs(); !slices.Equal(got, paragraphs) {
		t.Fatalf("paragraphs = %v, want %v", got, paragraphs)
	}
}
