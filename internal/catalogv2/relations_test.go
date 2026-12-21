package catalogv2

import (
	"context"
	"testing"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/catalog/v2"
)

func TestSpellAvailabilityRelations(t *testing.T) {
	rows := []Record{
		{Kind: "spells", Slug: "hold-person", Language: "en", Data: map[string]any{"slug": "hold-person"}},
		{Kind: "levels", Slug: "druid-3", Language: "en", Data: map[string]any{"slug": "druid-3", "level": 3.0}},
		{Kind: "features", Slug: "circle-of-the-land-arctic", Language: "en", Data: map[string]any{"slug": "circle-of-the-land-arctic"}},
		{Kind: "subclasses", Slug: "land", Language: "en", Data: map[string]any{
			"slug": "land", "spells": []any{map[string]any{"spell": map[string]any{"slug": "hold-person"}, "prerequisites": []any{
				map[string]any{"slug": "druid-3", "type": "level"},
				map[string]any{"slug": "circle-of-the-land-arctic", "type": "feature"},
			}}},
		}},
		{Kind: "traits", Slug: "innate-magic", Language: "en", Data: map[string]any{
			"slug": "innate-magic", "spells": []any{map[string]any{"spell": map[string]any{"slug": "hold-person"}}},
		}},
	}
	s := New("5e", func(context.Context) ([]Record, error) { return rows, nil }, nil)
	for _, tc := range []struct{ kind, slug, relation string }{{"subclasses", "land", "available"}, {"traits", "innate-magic", "grants"}} {
		target := &pb.Reference{Kind: tc.kind, Slug: tc.slug}
		related, err := s.ListRelated(t.Context(), &pb.ListRelatedRequest{Reference: target, Relations: []string{tc.relation}})
		if err != nil || len(related.GetItems()) != 1 || related.GetItems()[0].Target.GetSlug() != "hold-person" {
			t.Fatalf("%s: expected %s relation: %v %v", tc.slug, tc.relation, related, err)
		}
		if tc.kind == "subclasses" {
			resource, err := s.Get(t.Context(), &pb.GetRequest{Reference: target})
			if err != nil {
				t.Fatal(err)
			}
			if got := related.Items[0].Condition; got == "" || got != resource.Resource.Mechanics.Grants[0].Requirement.String() {
				t.Fatalf("lost availability requirement: %q", got)
			}
			grants, err := s.ListRelated(t.Context(), &pb.ListRelatedRequest{Reference: target, Relations: []string{"grants"}})
			if err != nil || len(grants.GetItems()) != 0 {
				t.Fatalf("subclass spell falsely granted: %v %v", grants, err)
			}
		}
	}
}

func TestAlternativeFeatPrerequisites(t *testing.T) {
	rows := sourceRecords(t, "5.5e", "feats", "Feats", "grappler")
	rows = append(rows, sourceRecords(t, "5.5e", "ability-scores", "Ability-Scores", "str", "dex")...)
	s := New("5.5e", func(context.Context) ([]Record, error) { return rows, nil }, nil)
	related, err := s.ListRelated(t.Context(), &pb.ListRelatedRequest{Reference: &pb.Reference{Kind: "feats", Slug: "grappler"}, Relations: []string{"requires"}})
	if err != nil || len(related.GetItems()) != 2 {
		t.Fatalf("Grappler prerequisites = %v, %v", related, err)
	}
}
