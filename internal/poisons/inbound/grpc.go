package inbound

import (
	"context"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/poisons/v1"
)

type GRPCHandler struct {
	pb.UnimplementedPoisonsServiceServer
	service DetailService
}

func (h *GRPCHandler) GetPoison(ctx context.Context, req *pb.GetPoisonRequest) (*pb.GetPoisonResponse, error) {
	record, err := h.service.GetDetail(ctx, req.GetSlug())
	if err != nil {
		return nil, err
	}

	return &pb.GetPoisonResponse{Poison: &pb.Poison{Slug: record.Slug, Name: record.Name, Type: record.Type}}, nil
}
