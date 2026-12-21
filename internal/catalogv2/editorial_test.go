package catalogv2

import (
	"encoding/json"
	"os"
	"testing"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/catalog/v2"
	"github.com/prodzombie/quintaedizione.api/internal/cataloglanguage"
)

func TestEditorialBlocksRetainSourceLinks(t *testing.T) {
	for _, tc := range []struct {
		language string
		links    int
	}{{"en", 163}, {"it", 175}} {
		t.Run(tc.language, func(t *testing.T) {
			file, err := os.ReadFile("../../data/srd/5.5e/" + tc.language + "/5e-SRD-Rules.json")
			if err != nil {
				t.Fatal(err)
			}
			var rules []map[string]any
			if err := json.Unmarshal(file, &rules); err != nil {
				t.Fatal(err)
			}
			s := New("5.5e", nil, nil)
			ctx := cataloglanguage.WithLanguage(t.Context(), tc.language)
			count := 0
			for _, rule := range rules {
				resource, err := s.resource(ctx, Record{Kind: "rules", Slug: str(rule["slug"]), Language: tc.language, SourceRevision: "upstream-revision", Data: rule})
				if err != nil {
					t.Fatal(err)
				}
				if resource.GetContentLanguage() != tc.language || resource.GetSourceRevision() != "upstream-revision" {
					t.Fatalf("missing localized provenance: %s", resource.Name)
				}
				if resource.GetData().GetFields()["desc"].GetStringValue() != str(rule["desc"]) {
					t.Fatalf("original markdown changed: %s", resource.Name)
				}
				seen := map[string]bool{}
				for _, block := range resource.GetBlocks() {
					if block.GetId() == "" || seen[block.GetId()] {
						t.Fatalf("invalid block identifier in %s: %s", resource.Name, block.GetId())
					}
					seen[block.GetId()] = true
					for _, segments := range [][]*pb.EditorialSegment{block.GetHeadingSegments(), block.GetSegments()} {
						for _, segment := range segments {
							if link := segment.GetLink(); link != nil {
								if !knownKind(link.GetKind()) || link.GetSlug() == "" || segment.GetText() == "" {
									t.Fatalf("invalid link in %s: %s", resource.Name, segment)
								}
								count++
							}
						}
					}
				}
			}
			if count != tc.links {
				t.Errorf("typed links = %d, want %d", count, tc.links)
			}
		})
	}
}

func TestEditorialSegmentsPreserveMarkdownAndLinkedSections(t *testing.T) {
	segments := editorialSegments("**Read [the rule](rules:combat#turns)** or [external](https://example.com).")
	if len(segments) != 3 || segments[0].GetText() != "**Read " || segments[1].GetText() != "the rule" || segments[1].GetLink().GetKind() != "rules" || segments[1].GetLink().GetSlug() != "combat" || segments[1].GetSection() != "turns" || segments[2].GetText() != "** or [external](https://example.com)." {
		t.Fatalf("segments = %v", segments)
	}
}
