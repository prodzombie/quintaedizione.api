package catalogv2

import (
	"regexp"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/catalog/v2"
	searchout "github.com/prodzombie/quintaedizione.api/internal/search/outbound"
)

var editorialLinkPattern = regexp.MustCompile(`\[([^\[\]\n]+)\]\(([a-z-]+):([^#)]+)(?:#([^)]*))?\)`)

func editorialSegments(markdown string) []*pb.EditorialSegment {
	var segments []*pb.EditorialSegment
	start := 0
	for _, match := range editorialLinkPattern.FindAllStringSubmatchIndex(markdown, -1) {
		kind := markdown[match[4]:match[5]]
		if !knownKind(kind) {
			continue
		}
		if start < match[0] {
			segments = append(segments, &pb.EditorialSegment{Text: markdown[start:match[0]]})
		}
		segment := &pb.EditorialSegment{
			Text: markdown[match[2]:match[3]],
			Link: &pb.Reference{Kind: kind, Slug: markdown[match[6]:match[7]]},
		}
		if match[8] >= 0 {
			segment.Section = markdown[match[8]:match[9]]
		}
		segments = append(segments, segment)
		start = match[1]
	}
	if start < len(markdown) {
		segments = append(segments, &pb.EditorialSegment{Text: markdown[start:]})
	}
	return segments
}

func editorialBlocks(record Record) []*pb.EditorialBlock {
	document := record.Document
	if document == nil {
		document = searchout.ProjectSearchDocument(record.Kind, record.Slug, record.Language, record.Data)
	}
	var blocks []*pb.EditorialBlock
	for _, section := range document.GetSections() {
		blocks = append(blocks, &pb.EditorialBlock{
			Id:              section.SectionId,
			Heading:         section.Heading,
			HeadingSegments: editorialSegments(section.Heading),
			Segments:        editorialSegments(section.Text),
		})
	}
	return blocks
}
