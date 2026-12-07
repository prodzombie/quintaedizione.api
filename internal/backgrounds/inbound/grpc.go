package inbound

import (
	"context"
	pb "github.com/prodzombie/quintaedizione.api/api/proto/backgrounds/v1"
	"github.com/prodzombie/quintaedizione.api/internal/backgrounds"
)

type GRPCHandler struct {
	pb.UnimplementedBackgroundsServiceServer
	service *backgrounds.Service
}

func (h *GRPCHandler) GetBackground(ctx context.Context, req *pb.GetBackgroundRequest) (*pb.GetBackgroundResponse, error) {
	record, err := h.service.Get(ctx, req.GetSlug())
	if err != nil {
		return nil, err
	}
	detail := &pb.Background{Slug: record.Slug, Name: record.Name}
	if ref := record.Feat; ref != nil {
		detail.Feat = &pb.FeatReference{Slug: ref.Slug, Name: ref.Name}
	}
	return &pb.GetBackgroundResponse{Background: detail}, nil
}
