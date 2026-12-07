package inbound

import (
	"context"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/ancestry/v1"
	"github.com/prodzombie/quintaedizione.api/internal/ancestry"
	platformgrpc "github.com/prodzombie/quintaedizione.api/internal/platform/grpc"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
)

type GRPCHandler struct {
	listRaces   func(context.Context) ([]platformmongo.Summary, error)
	listSpecies platformgrpc.PageReader
	pb.UnimplementedAncestryServiceServer
	service *ancestry.Service
}

func (h *GRPCHandler) GetSpecies(ctx context.Context, req *pb.GetSpeciesRequest) (*pb.GetSpeciesResponse, error) {
	if err := platformgrpc.ValidateSlug(req.GetSlug()); err != nil {
		return nil, err
	}
	record, err := h.service.GetSpecies(ctx, req.GetSlug())
	if err != nil {
		return nil, platformgrpc.ReadError(err, "species", req.GetSlug())
	}
	detail := &pb.Species{Slug: record.Slug, Name: record.Name, Speed: int32(record.Speed)}

	return &pb.GetSpeciesResponse{Species: detail}, nil
}

func (h *GRPCHandler) GetRace(ctx context.Context, req *pb.GetRaceRequest) (*pb.GetRaceResponse, error) {
	if err := platformgrpc.ValidateSlug(req.GetSlug()); err != nil {
		return nil, err
	}
	record, err := h.service.GetRace(ctx, req.GetSlug())
	if err != nil {
		return nil, platformgrpc.ReadError(err, "race", req.GetSlug())
	}
	detail := &pb.Race{Slug: record.Slug, Name: record.Name, Speed: int32(record.Speed)}

	return &pb.GetRaceResponse{Race: detail}, nil
}

func (h *GRPCHandler) ListSpecies(ctx context.Context, req *pb.ListSpeciesRequest) (*pb.ListSpeciesResponse, error) {

	records, next, err := h.listSpecies(ctx, req.GetPageSize(), req.GetPageToken(), nil)
	if err != nil {
		return nil, platformgrpc.ReadError(err, "species", "")
	}
	response := &pb.ListSpeciesResponse{NextPageToken: next}
	for _, record := range records {
		response.Items = append(response.Items, &pb.Summary{Slug: record.Slug, Name: record.Name})
	}
	return response, nil
}

func NewGRPCHandler(service *ancestry.Service, listSpecies platformgrpc.PageReader, listRaces func(context.Context) ([]platformmongo.Summary, error)) *GRPCHandler {
	return &GRPCHandler{service: service, listSpecies: listSpecies, listRaces: listRaces}
}

func (h *GRPCHandler) ListRaces(ctx context.Context, req *pb.ListRacesRequest) (*pb.ListRacesResponse, error) {
	records, err := h.listRaces(ctx)
	if err != nil {
		return nil, platformgrpc.ReadError(err, "races", "")
	}
	response := &pb.ListRacesResponse{}
	for _, record := range records {
		response.Items = append(response.Items, &pb.Summary{Slug: record.Slug, Name: record.Name})
	}
	return response, nil
}
