package inbound

import (
	"context"
	"testing"

	damagetypesv1 "github.com/prodzombie/quintaedizione.api/api/proto/damagetypes/v1"
	"github.com/prodzombie/quintaedizione.api/internal/damagetypes"
)

type detailFunc func(context.Context, string) (*damagetypes.DamageType, error)

func (f detailFunc) GetDamageType(ctx context.Context, slug string) (*damagetypes.DamageType, error) {
	return f(ctx, slug)
}

func TestGetDamageTypeReturnsDetails(t *testing.T) {
	ctx := t.Context()
	service := detailFunc(func(c context.Context, slug string) (*damagetypes.DamageType, error) {
		if c != ctx || slug != "acid" {
			t.Fatalf("lookup received context %v, slug %q", c, slug)
		}
		field := "Corrosive liquids, digestive enzymes"
		return &damagetypes.DamageType{Slug: "acid", Name: "Acid", Description: []string{field}}, nil
	})
	handler := NewGRPCHandler(service, nil)
	response, err := handler.GetDamageType(ctx, &damagetypesv1.GetDamageTypeRequest{Slug: "acid"})
	if err != nil {
		t.Fatal(err)
	}
	got := response.GetDamageType()
	if got.GetSlug() != "acid" || got.GetName() != "Acid" || len(got.GetDescription()) != 1 || got.GetDescription()[0] != "Corrosive liquids, digestive enzymes" {
		t.Fatalf("unexpected details: %v", got)
	}
}
