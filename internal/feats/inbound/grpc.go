package inbound

import (
	"context"

	featsv1 "github.com/prodzombie/quintaedizione.api/api/proto/feats/v1"
	"github.com/prodzombie/quintaedizione.api/internal/feats"
)

type detailReader interface {
	Get(context.Context, string) (*feats.Feat, error)
}

type GRPCHandler struct {
	featsv1.UnimplementedFeatsServiceServer
	service detailReader
}

func NewGRPCHandler(service detailReader) *GRPCHandler {
	return &GRPCHandler{service: service}
}

func (h *GRPCHandler) GetFeat(ctx context.Context, request *featsv1.GetFeatRequest) (*featsv1.GetFeatResponse, error) {
	record, err := h.service.Get(ctx, request.GetSlug())
	if err != nil {
		return nil, err
	}

	return &featsv1.GetFeatResponse{Feat: &featsv1.Feat{Slug: record.Slug, Name: record.Name, Type: record.Type}}, nil
}
