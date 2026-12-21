package catalogv2

import (
	"testing"

	searchout "github.com/prodzombie/quintaedizione.api/internal/search/outbound"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func TestEditorialBlocksRetainSourceLinks(t *testing.T) {
	const text = "## [Regola](rules:combat)\n\n**Vedi [Prono](conditions:prone)**"
	data := bson.M{"desc": text}
	r := Record{Kind: "rules", Slug: "example", Language: "it", SourceRevision: "source", Data: data, Document: searchout.ProjectSearchDocument("rules", "example", "it", data)}
	resource, err := New("5.5e", nil, nil).resource(t.Context(), r)
	if err != nil {
		t.Fatal(err)
	}
	if resource.ContentLanguage != "it" || resource.SourceRevision != "source" || resource.Data.Fields["desc"].GetStringValue() != text {
		t.Fatalf("source = %v", resource)
	}
	if len(resource.Blocks) != 1 {
		t.Fatal(resource.Blocks)
	}
	block := resource.Blocks[0]
	if block.Id != "description/1" || block.HeadingSegments[0].Link.GetSlug() != "combat" || block.Segments[1].Link.GetSlug() != "prone" {
		t.Fatal(block)
	}
}

func TestEditorialSegmentsPreserveMarkdownAndLinkedSections(t *testing.T) {
	segments := editorialSegments("**Read [the rule](rules:combat#turns)** or [external](https://example.com).")
	if len(segments) != 3 || segments[0].GetText() != "**Read " || segments[1].GetText() != "the rule" || segments[1].GetLink().GetKind() != "rules" || segments[1].GetLink().GetSlug() != "combat" || segments[1].GetSection() != "turns" || segments[2].GetText() != "** or [external](https://example.com)." {
		t.Fatalf("segments = %v", segments)
	}
}
