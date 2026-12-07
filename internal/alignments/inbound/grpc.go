package inbound

import (
	"context"
	pb "github.com/prodzombie/quintaedizione.api/api/proto/alignments/v1"
	"github.com/prodzombie/quintaedizione.api/internal/alignments"
	platformgrpc "github.com/prodzombie/quintaedizione.api/internal/platform/grpc"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
)

type GRPCHandler struct {
	listAlignments func(context.Context) ([]platformmongo.Summary, error)
	pb.UnimplementedAlignmentsServiceServer
	service *alignments.Service
}

func (h *GRPCHandler) GetAlignment(ctx context.Context, req *pb.GetAlignmentRequest) (*pb.GetAlignmentResponse, error) {
	if err := platformgrpc.ValidateSlug(req.GetSlug()); err != nil {
		return nil, err
	}
	record, err := h.service.GetAlignment(ctx, req.GetSlug())
	if err != nil {
		return nil, platformgrpc.ReadError(err, "alignment", req.GetSlug())
	}
	detail := &pb.Alignment{Slug: record.Slug, Name: record.Name, Abbreviation: record.Abbreviation, Description: record.Description}

	return &pb.GetAlignmentResponse{Alignment: detail}, nil
}

func NewGRPCHandler(service *alignments.Service, listAlignments func(context.Context) ([]platformmongo.Summary, error)) *GRPCHandler {
	return &GRPCHandler{service: service, listAlignments: listAlignments}
}

func (h *GRPCHandler) ListAlignments(ctx context.Context, req *pb.ListAlignmentsRequest) (*pb.ListAlignmentsResponse, error) {
	records, err := h.listAlignments(ctx)
	if err != nil {
		return nil, platformgrpc.ReadError(err, "alignments", "")
	}
	response := &pb.ListAlignmentsResponse{}
	for _, record := range records {
		response.Items = append(response.Items, &pb.Summary{Slug: record.Slug, Name: record.Name})
	}
	return response, nil
}
