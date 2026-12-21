package inbound

import (
	"context"
	"testing"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/proficiencies/v1"
	"github.com/prodzombie/quintaedizione.api/internal/proficiencies"
)

type detailFunc func(context.Context, string) (*proficiencies.Proficiency, error)

func (f detailFunc) Get(ctx context.Context, slug string) (*proficiencies.Proficiency, error) {
	return f(ctx, slug)
}

func TestGetProficiency(t *testing.T) {
	ctx := t.Context()
	handler := &GRPCHandler{service: detailFunc(func(got context.Context, slug string) (*proficiencies.Proficiency, error) {
		if got != ctx || slug != "light-armor" {
			t.Fatalf("unexpected lookup context or slug %q", slug)
		}
		return &proficiencies.Proficiency{Slug: "light-armor", Name: "Light Armor", Races: &[]proficiencies.Reference{{Slug: "high-elf", Kind: "subraces"}, {Slug: "elf"}}, Reference: proficiencies.Reference{Slug: "light-armor"}}, nil
	})}
	resp, err := handler.GetProficiency(ctx, &pb.GetProficiencyRequest{Slug: "light-armor"})
	if err != nil {
		t.Fatal(err)
	}
	detail := resp.GetProficiency()
	if detail.GetSlug() != "light-armor" || detail.GetName() != "Light Armor" || detail.GetSubject().GetReference().GetSlug() != "light-armor" {
		t.Fatalf("GetProficiency = %v, want Light Armor with reference_slug %q", detail, "light-armor")
	}
	races := detail.GetGrantedBy().GetRaces()
	if len(races) != 2 || races[0].GetKind() != "subraces" || races[1].Kind != nil {
		t.Fatalf("grantors = %v, want explicit subraces kind only on High Elf", races)
	}
}
