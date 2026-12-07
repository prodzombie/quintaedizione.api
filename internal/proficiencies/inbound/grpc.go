package inbound

import (
	"context"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/proficiencies/v1"
)

type GRPCHandler struct {
	pb.UnimplementedProficienciesServiceServer
	service Service
}

func (h *GRPCHandler) GetProficiency(ctx context.Context, req *pb.GetProficiencyRequest) (*pb.GetProficiencyResponse, error) {
	record, err := h.service.Get(ctx, req.GetSlug())
	if err != nil {
		return nil, err
	}

	return &pb.GetProficiencyResponse{Proficiency: &pb.Proficiency{Slug: record.Slug, Name: record.Name, ReferenceSlug: record.Reference.Slug}}, nil
}
