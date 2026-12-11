package inbound

import (
	"context"

	featsv1 "github.com/prodzombie/quintaedizione.api/api/proto/feats/v1"
	platformgrpc "github.com/prodzombie/quintaedizione.api/internal/platform/grpc"
)

type GRPCHandler struct {
	featsv1.UnimplementedFeatsServiceServer
	service Service
	list    platformgrpc.PageReader
}

func NewGRPCHandler(service Service, list platformgrpc.PageReader) *GRPCHandler {
	return &GRPCHandler{service: service, list: list}
}

func (h *GRPCHandler) ListFeats(ctx context.Context, request *featsv1.ListFeatsRequest) (*featsv1.ListFeatsResponse, error) {
	summaries, next, err := h.list(ctx, request.GetPageSize(), request.GetPageToken(), nil)
	if err != nil {
		return nil, platformgrpc.ReadError(err, "feats", "")
	}
	response := &featsv1.ListFeatsResponse{NextPageToken: next}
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

	detail := &featsv1.Feat{}
	if err := platformgrpc.DecodeDetail(record, detail); err != nil {
		return nil, platformgrpc.ReadError(err, "feat", request.GetSlug())
	}
	return &featsv1.GetFeatResponse{Feat: detail}, nil
}
