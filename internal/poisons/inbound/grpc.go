package inbound

import (
	"context"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/poisons/v1"
	platformgrpc "github.com/prodzombie/quintaedizione.api/internal/platform/grpc"
)

type GRPCHandler struct {
	pb.UnimplementedPoisonsServiceServer
	service DetailService
	list    platformgrpc.PageReader
}

func NewGRPCHandler(service DetailService, list platformgrpc.PageReader) *GRPCHandler {
	return &GRPCHandler{service: service, list: list}
}

func (h *GRPCHandler) ListPoisons(ctx context.Context, req *pb.ListPoisonsRequest) (*pb.ListPoisonsResponse, error) {
	items, next, err := h.list(ctx, req.GetPageSize(), req.GetPageToken(), nil)
	if err != nil {
		return nil, platformgrpc.ReadError(err, "poisons", "")
	}
	response := &pb.ListPoisonsResponse{NextPageToken: next}
	for _, item := range items {
		response.Items = append(response.Items, &pb.PoisonSummary{Slug: item.Slug, Name: item.Name})
	}
	return response, nil
}

func (h *GRPCHandler) GetPoison(ctx context.Context, req *pb.GetPoisonRequest) (*pb.GetPoisonResponse, error) {
	if err := platformgrpc.ValidateSlug(req.GetSlug()); err != nil {
		return nil, err
	}
	record, err := h.service.GetDetail(ctx, req.GetSlug())
	if err != nil {
		return nil, platformgrpc.ReadError(err, "poison", req.GetSlug())
	}

	return &pb.GetPoisonResponse{Poison: &pb.Poison{Slug: record.Slug, Name: record.Name, Type: record.Type, Cost: int64(record.Cost), CostUnit: record.CostUnit, Description: record.Description}}, nil
}
