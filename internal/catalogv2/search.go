package catalogv2

import (
	"context"
	"slices"
	"strings"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/catalog/v2"
	searchpb "github.com/prodzombie/quintaedizione.api/api/proto/search/v1"
	"github.com/prodzombie/quintaedizione.api/internal/cataloglanguage"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *Service) ListSearchDocuments(ctx context.Context, req *pb.ListSearchDocumentsRequest) (*pb.ListSearchDocumentsResponse, error) {
	p, err := s.current(ctx)
	if err != nil {
		return nil, err
	}
	lang := cataloglanguage.FromContext(ctx)
	docs := p.documents[lang]
	start, end, next, err := page(p, "documents:"+lang, &pb.ListSearchDocumentsRequest{}, req.GetPageSize(), req.GetPageToken(), len(docs))
	if err != nil {
		return nil, err
	}
	return &pb.ListSearchDocumentsResponse{Items: docs[start:end], NextPageToken: next, Revision: p.revision}, nil
}

func searchHit(doc *searchpb.SearchDocument, section, text, query string) *pb.SearchResult {
	runes := []rune(text)
	lower := []rune(strings.ToLower(text))
	term := []rune(query)
	for i := 0; i+len(term) <= len(lower); i++ {
		if string(lower[i:i+len(term)]) != query {
			continue
		}
		if i+len(term) > len(runes) {
			return nil
		}
		before := string(runes[max(0, i-60):i])
		match := string(runes[i : i+len(term)])
		after := string(runes[i+len(term) : min(len(runes), i+len(term)+60)])
		return &pb.SearchResult{Reference: &pb.Reference{Kind: doc.ResourceType, Slug: doc.Slug}, Name: doc.Name, ClassSlug: doc.ClassSlug, Section: section, Excerpt: before + match + after, ExcerptBefore: before, ExcerptMatch: match, ExcerptAfter: after}
	}
	return nil
}
func (s *Service) Search(ctx context.Context, req *pb.SearchRequest) (*pb.SearchResponse, error) {
	for _, kind := range req.GetKinds() {
		if !knownKind(kind) {
			return nil, status.Error(codes.InvalidArgument, "kinds: unknown resource kind")
		}
	}
	p, err := s.current(ctx)
	if err != nil {
		return nil, err
	}
	q := strings.ToLower(strings.TrimSpace(req.GetQuery()))
	out := &pb.SearchResponse{Revision: p.revision}
	if q == "" {
		return out, nil
	}
	docs := p.documents[cataloglanguage.FromContext(ctx)]
	seen := map[string]bool{}
	for _, doc := range docs {
		if len(req.GetKinds()) > 0 && !slices.Contains(req.GetKinds(), doc.ResourceType) {
			continue
		}
		for _, text := range []string{doc.Name, doc.Slug, doc.EnglishName} {
			if hit := searchHit(doc, "", text, q); hit != nil {
				out.Items = append(out.Items, hit)
				seen[doc.ResourceType+":"+doc.Slug] = true
				break
			}
		}
		if len(out.Items) >= 20 {
			return out, nil
		}
	}
	for _, doc := range docs {
		if len(req.GetKinds()) > 0 && !slices.Contains(req.GetKinds(), doc.ResourceType) {
			continue
		}
		if seen[doc.ResourceType+":"+doc.Slug] {
			continue
		}
		for _, section := range doc.Sections {
			if hit := searchHit(doc, section.SectionId, section.Text, q); hit != nil {
				out.Items = append(out.Items, hit)
				break
			}
		}
		if len(out.Items) >= 20 {
			break
		}
	}
	return out, nil
}
