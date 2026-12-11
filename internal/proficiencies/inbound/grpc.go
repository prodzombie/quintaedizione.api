package inbound

import (
	"context"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/proficiencies/v1"
	platformgrpc "github.com/prodzombie/quintaedizione.api/internal/platform/grpc"
)

type GRPCHandler struct {
	pb.UnimplementedProficienciesServiceServer
	service Service
	list    platformgrpc.PageReader
}

func NewGRPCHandler(service Service, list platformgrpc.PageReader) *GRPCHandler {
	return &GRPCHandler{service: service, list: list}
}

func (h *GRPCHandler) ListProficiencies(ctx context.Context, req *pb.ListProficienciesRequest) (*pb.ListProficienciesResponse, error) {
	items, next, err := h.list(ctx, req.GetPageSize(), req.GetPageToken(), nil)
	if err != nil {
		return nil, platformgrpc.ReadError(err, "proficiencies", "")
	}
	response := &pb.ListProficienciesResponse{NextPageToken: next}
	for _, item := range items {
		response.Items = append(response.Items, &pb.ProficiencySummary{Slug: item.Slug, Name: item.Name})
	}
	return response, nil
}

func (h *GRPCHandler) GetProficiency(ctx context.Context, req *pb.GetProficiencyRequest) (*pb.GetProficiencyResponse, error) {
	if err := platformgrpc.ValidateSlug(req.GetSlug()); err != nil {
		return nil, err
	}
	record, err := h.service.Get(ctx, req.GetSlug())
	if err != nil {
		return nil, platformgrpc.ReadError(err, "proficiency", req.GetSlug())
	}

	detail := &pb.Proficiency{}
	if err := platformgrpc.DecodeDetail(record.Detail(), detail); err != nil {
		return nil, platformgrpc.ReadError(err, "proficiency", req.GetSlug())
	}
	return &pb.GetProficiencyResponse{Proficiency: detail}, nil
}
