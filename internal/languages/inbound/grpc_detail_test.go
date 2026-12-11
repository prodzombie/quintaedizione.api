package inbound

import (
	"context"
	"testing"

	languagesv1 "github.com/prodzombie/quintaedizione.api/api/proto/languages/v1"
	"github.com/prodzombie/quintaedizione.api/internal/languages"
)

type detailFunc func(context.Context, string) (*languages.Language, error)

func (f detailFunc) GetLanguage(ctx context.Context, slug string) (*languages.Language, error) {
	return f(ctx, slug)
}

func TestGetLanguageReturnsDetails(t *testing.T) {
	ctx := t.Context()
	service := detailFunc(func(c context.Context, slug string) (*languages.Language, error) {
		if c != ctx || slug != "common" {
			t.Fatalf("lookup received context %v, slug %q", c, slug)
		}
		field := false
		script := "Common"
		return &languages.Language{Slug: "common", Name: "Common", IsRare: &field, Script: &script, TypicalSpeakers: &[]string{"Humans"}}, nil
	})
	handler := NewGRPCHandler(service, nil)
	response, err := handler.GetLanguage(ctx, &languagesv1.GetLanguageRequest{Slug: "common"})
	if err != nil {
		t.Fatal(err)
	}
	got := response.GetLanguage()
	if got.GetSlug() != "common" || got.GetName() != "Common" || got.IsRare == nil || got.GetIsRare() != false || got.GetScript() != "Common" || len(got.GetTypicalSpeakers()) != 1 {
		t.Fatalf("unexpected details: %v", got)
	}
}
