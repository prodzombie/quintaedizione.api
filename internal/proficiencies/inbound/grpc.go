package inbound

import (
	"context"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/proficiencies/v1"
	platformgrpc "github.com/prodzombie/quintaedizione.api/internal/platform/grpc"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
)

type GRPCHandler struct {
	pb.UnimplementedProficienciesServiceServer
	service Service
	list    func(context.Context) ([]platformmongo.Summary, error)
}

func NewGRPCHandler(service Service, list func(context.Context) ([]platformmongo.Summary, error)) *GRPCHandler {
	return &GRPCHandler{service: service, list: list}
}

func (h *GRPCHandler) ListProficiencies(ctx context.Context, req *pb.ListProficienciesRequest) (*pb.ListProficienciesResponse, error) {
	items, err := h.list(ctx)
	if err != nil {
		return nil, platformgrpc.ReadError(err, "proficiencies", "")
	}
	response := &pb.ListProficienciesResponse{}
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

	return &pb.GetProficiencyResponse{Proficiency: &pb.Proficiency{Slug: record.Slug, Name: record.Name, ReferenceSlug: record.Reference.Slug}}, nil
}
