package inbound

import (
	"context"

	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"

	featsv1 "github.com/prodzombie/quintaedizione.api/api/proto/feats/v1"
	"github.com/prodzombie/quintaedizione.api/internal/feats"
)

type detailReader interface {
	Get(context.Context, string) (*feats.Feat, error)
}

type GRPCHandler struct {
	featsv1.UnimplementedFeatsServiceServer
	service detailReader
	list    func(context.Context) ([]platformmongo.Summary, error)
}

func NewGRPCHandler(service detailReader, list func(context.Context) ([]platformmongo.Summary, error)) *GRPCHandler {
	return &GRPCHandler{service: service, list: list}
}

func (h *GRPCHandler) ListFeats(ctx context.Context, _ *featsv1.ListFeatsRequest) (*featsv1.ListFeatsResponse, error) {
	summaries, err := h.list(ctx)
	if err != nil {
		return nil, err
	}
	response := &featsv1.ListFeatsResponse{}
	for _, summary := range summaries {
		response.Items = append(response.Items, &featsv1.FeatSummary{Slug: summary.Slug, Name: summary.Name})
	}
	return response, nil
}

func (h *GRPCHandler) GetFeat(ctx context.Context, request *featsv1.GetFeatRequest) (*featsv1.GetFeatResponse, error) {
	record, err := h.service.Get(ctx, request.GetSlug())
	if err != nil {
		return nil, err
	}

	return &featsv1.GetFeatResponse{Feat: &featsv1.Feat{Slug: record.Slug, Name: record.Name, Type: record.Type}}, nil
}
