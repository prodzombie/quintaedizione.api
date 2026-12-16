package inbound

import (
	"context"
	"errors"

	searchv1 "github.com/prodzombie/quintaedizione.api/api/proto/search/v1"
	"github.com/prodzombie/quintaedizione.api/internal/search"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type SearchService interface {
	Find(context.Context, string) ([]search.Result, error)
}

type SearchDocumentService interface {
	ListSearchDocuments(context.Context, string, int32) ([]search.Entry, string, string, error)
}

type GRPCHandler struct {
	searchv1.UnimplementedSearchServiceServer
	service SearchService
}

func NewGRPCHandler(service SearchService) *GRPCHandler {
	return &GRPCHandler{service: service}
}

func (h *GRPCHandler) Search(ctx context.Context, request *searchv1.SearchRequest) (*searchv1.SearchResponse, error) {
	results, err := h.service.Find(ctx, request.GetQuery())
	if err != nil {
		return nil, status.Error(codes.Internal, "search unavailable")
	}
	response := &searchv1.SearchResponse{Items: make([]*searchv1.SearchResult, 0, len(results))}
	for _, result := range results {
		item := &searchv1.SearchResult{
			ResourceType: result.Type,
			Slug:         result.ID,
			ClassSlug:    result.ClassSlug,
			Name:         result.Name,
		}
		matched := false
		for _, segment := range result.Excerpt {
			if segment.Match {
				item.ExcerptMatch += segment.Text
				matched = true
			} else if matched {
				item.ExcerptAfter += segment.Text
			} else {
				item.ExcerptBefore += segment.Text
			}
		}
		response.Items = append(response.Items, item)
	}
	return response, nil
}

func (h *GRPCHandler) ListSearchDocuments(ctx context.Context, request *searchv1.ListSearchDocumentsRequest) (*searchv1.ListSearchDocumentsResponse, error) {
	service, ok := h.service.(SearchDocumentService)
	if !ok {
		return nil, status.Error(codes.Internal, "search unavailable")
	}
	entries, revision, next, err := service.ListSearchDocuments(ctx, request.GetPageToken(), request.GetPageSize())
	if err != nil {
		if errors.Is(err, search.ErrInvalidPageToken) {
			return nil, status.Error(codes.InvalidArgument, "invalid search document page token")
		}
		return nil, status.Error(codes.Internal, "search unavailable")
	}
	response := &searchv1.ListSearchDocumentsResponse{Revision: revision, NextPageToken: next, Items: make([]*searchv1.SearchDocument, 0, len(entries))}
	for _, entry := range entries {
		item := &searchv1.SearchDocument{ResourceType: entry.Type, Slug: entry.ID, ClassSlug: entry.ClassSlug, Name: entry.Name, EnglishName: entry.EnglishName, SpellLevel: entry.SpellLevel, SpellRange: entry.SpellRange, SpellCastingTime: entry.SpellCastingTime, MonsterArmorClass: entry.MonsterArmorClass, MonsterHitPoints: entry.MonsterHitPoints, MonsterChallengeRating: entry.MonsterChallengeRating}
		for _, fact := range entry.QuickFacts {
			item.QuickFacts = append(item.QuickFacts, &searchv1.QuickFact{Label: fact.Label, Value: fact.Value})
		}
		for _, section := range entry.Sections {
			item.Sections = append(item.Sections, &searchv1.SearchSection{SectionId: section.ID, Heading: section.Heading, Text: section.Text})
		}
		response.Items = append(response.Items, item)
	}
	return response, nil
}
