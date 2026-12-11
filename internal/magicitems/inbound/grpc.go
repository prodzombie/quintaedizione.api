package inbound

import (
	"context"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/magicitems/v1"
	platformgrpc "github.com/prodzombie/quintaedizione.api/internal/platform/grpc"
)

type GRPCHandler struct {
	pb.UnimplementedMagicItemsServiceServer
	service DetailService
	list    platformgrpc.PageReader
}

func NewGRPCHandler(service DetailService, list platformgrpc.PageReader) *GRPCHandler {
	return &GRPCHandler{service: service, list: list}
}

func (h *GRPCHandler) ListMagicItems(ctx context.Context, req *pb.ListMagicItemsRequest) (*pb.ListMagicItemsResponse, error) {
	items, next, err := h.list(ctx, req.GetPageSize(), req.GetPageToken(), nil)
	if err != nil {
		return nil, platformgrpc.ReadError(err, "magic items", "")
	}
	response := &pb.ListMagicItemsResponse{NextPageToken: next}
	for _, item := range items {
		response.Items = append(response.Items, &pb.MagicItemSummary{Slug: item.Slug, Name: item.Name})
	}
	return response, nil
}

func (h *GRPCHandler) GetMagicItem(ctx context.Context, req *pb.GetMagicItemRequest) (*pb.GetMagicItemResponse, error) {
	if err := platformgrpc.ValidateSlug(req.GetSlug()); err != nil {
		return nil, err
	}
	record, err := h.service.GetDetail(ctx, req.GetSlug())
	if err != nil {
		return nil, platformgrpc.ReadError(err, "magic item", req.GetSlug())
	}

	item := &pb.MagicItem{}
	if err := platformgrpc.DecodeDetail(record, item); err != nil {
		return nil, platformgrpc.ReadError(err, "magic item", req.GetSlug())
	}
	return &pb.GetMagicItemResponse{MagicItem: item}, nil
}
