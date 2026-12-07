package inbound

import (
	"context"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/magicitems/v1"
)

type GRPCHandler struct {
	pb.UnimplementedMagicItemsServiceServer
	service DetailService
}

func (h *GRPCHandler) GetMagicItem(ctx context.Context, req *pb.GetMagicItemRequest) (*pb.GetMagicItemResponse, error) {
	record, err := h.service.GetDetail(ctx, req.GetSlug())
	if err != nil {
		return nil, err
	}

	return &pb.GetMagicItemResponse{MagicItem: &pb.MagicItem{Slug: record.Slug, Name: record.Name, RarityName: record.Rarity.Name}}, nil
}
