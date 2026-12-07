package inbound

import (
	"context"

	featsv1 "github.com/prodzombie/quintaedizione.api/api/proto/feats/v1"
	platformgrpc "github.com/prodzombie/quintaedizione.api/internal/platform/grpc"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
)

type GRPCHandler struct {
	featsv1.UnimplementedFeatsServiceServer
	service Service
	list    func(context.Context) ([]platformmongo.Summary, error)
}

func NewGRPCHandler(service Service, list func(context.Context) ([]platformmongo.Summary, error)) *GRPCHandler {
	return &GRPCHandler{service: service, list: list}
}

func (h *GRPCHandler) ListFeats(ctx context.Context, _ *featsv1.ListFeatsRequest) (*featsv1.ListFeatsResponse, error) {
	summaries, err := h.list(ctx)
	if err != nil {
		return nil, platformgrpc.ReadError(err, "feats", "")
	}
	response := &featsv1.ListFeatsResponse{}
	for _, summary := range summaries {
		response.Items = append(response.Items, &featsv1.FeatSummary{Slug: summary.Slug, Name: summary.Name})
	}
	return response, nil
}

func (h *GRPCHandler) GetFeat(ctx context.Context, request *featsv1.GetFeatRequest) (*featsv1.GetFeatResponse, error) {
	if err := platformgrpc.ValidateSlug(request.GetSlug()); err != nil {
		return nil, err
	}
	record, err := h.service.Get(ctx, request.GetSlug())
	if err != nil {
		return nil, platformgrpc.ReadError(err, "feat", request.GetSlug())
	}

	return &featsv1.GetFeatResponse{Feat: &featsv1.Feat{Slug: record.Slug, Name: record.Name, Type: record.Type}}, nil
}
