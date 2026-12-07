package inbound

import (
	"context"
	pb "github.com/prodzombie/quintaedizione.api/api/proto/ancestry/v1"
	"github.com/prodzombie/quintaedizione.api/internal/ancestry"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
)

type GRPCHandler struct {
	listSpecies func(context.Context) ([]platformmongo.Summary, error)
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

func (h *GRPCHandler) GetRace(ctx context.Context, req *pb.GetRaceRequest) (*pb.GetRaceResponse, error) {
	record, err := h.service.GetRace(ctx, req.GetSlug())
	if err != nil {
		return nil, err
	}
	detail := &pb.Race{Slug: record.Slug, Name: record.Name, Speed: int32(record.Speed)}

	return &pb.GetRaceResponse{Race: detail}, nil
}

func (h *GRPCHandler) ListSpecies(ctx context.Context, req *pb.ListSpeciesRequest) (*pb.ListSpeciesResponse, error) {
	records, err := h.listSpecies(ctx)
	if err != nil {
		return nil, err
	}
	response := &pb.ListSpeciesResponse{}
	for _, record := range records {
		response.Items = append(response.Items, &pb.Summary{Slug: record.Slug, Name: record.Name})
	}
	return response, nil
}
