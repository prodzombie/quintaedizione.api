package inbound

import (
	"context"

	searchv1 "github.com/prodzombie/quintaedizione.api/api/proto/search/v1"
	"github.com/prodzombie/quintaedizione.api/internal/search"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type SearchService interface {
	Find(context.Context, string) ([]search.Result, error)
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
