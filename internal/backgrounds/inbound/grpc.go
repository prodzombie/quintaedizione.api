package inbound

import (
	"context"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/backgrounds/v1"
	"github.com/prodzombie/quintaedizione.api/internal/backgrounds"
	platformgrpc "github.com/prodzombie/quintaedizione.api/internal/platform/grpc"
)

type GRPCHandler struct {
	listBackgrounds platformgrpc.PageReader
	pb.UnimplementedBackgroundsServiceServer
	service *backgrounds.Service
}

func (h *GRPCHandler) GetBackground(ctx context.Context, req *pb.GetBackgroundRequest) (*pb.GetBackgroundResponse, error) {
	if err := platformgrpc.ValidateSlug(req.GetSlug()); err != nil {
		return nil, err
	}
	record, err := h.service.Get(ctx, req.GetSlug())
	if err != nil {
		return nil, platformgrpc.ReadError(err, "background", req.GetSlug())
	}
	detail := &pb.Background{}
	if err := platformgrpc.DecodeDetail(record.Detail(), detail); err != nil {
		return nil, platformgrpc.ReadError(err, "background", req.GetSlug())
	}
	return &pb.GetBackgroundResponse{Background: detail}, nil
}

func NewGRPCHandler(service *backgrounds.Service, listBackgrounds platformgrpc.PageReader) *GRPCHandler {
	return &GRPCHandler{service: service, listBackgrounds: listBackgrounds}
}

func (h *GRPCHandler) ListBackgrounds(ctx context.Context, req *pb.ListBackgroundsRequest) (*pb.ListBackgroundsResponse, error) {

	records, next, err := h.listBackgrounds(ctx, req.GetPageSize(), req.GetPageToken(), nil)
	if err != nil {
		return nil, platformgrpc.ReadError(err, "backgrounds", "")
	}
	response := &pb.ListBackgroundsResponse{NextPageToken: next}
	for _, record := range records {
		response.Items = append(response.Items, &pb.Summary{Slug: record.Slug, Name: record.Name})
	}
	return response, nil
}
