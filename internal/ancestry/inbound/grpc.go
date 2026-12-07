package inbound

import (
	"context"
	pb "github.com/prodzombie/quintaedizione.api/api/proto/ancestry/v1"
	"github.com/prodzombie/quintaedizione.api/internal/ancestry"
)

type GRPCHandler struct {
	pb.UnimplementedAncestryServiceServer
	service *ancestry.Service
}

func (h *GRPCHandler) GetSpecies(ctx context.Context, req *pb.GetSpeciesRequest) (*pb.GetSpeciesResponse, error) {
	record, err := h.service.GetSpecies(ctx, req.GetSlug())
	if err != nil {
		return nil, err
	}
	detail := &pb.Species{Slug: record.Slug, Name: record.Name, Speed: int32(record.Speed)}

	return &pb.GetSpeciesResponse{Species: detail}, nil
}
