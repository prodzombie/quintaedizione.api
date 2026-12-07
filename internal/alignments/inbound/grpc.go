package inbound

import (
	"context"
	pb "github.com/prodzombie/quintaedizione.api/api/proto/alignments/v1"
	"github.com/prodzombie/quintaedizione.api/internal/alignments"
)

type GRPCHandler struct {
	pb.UnimplementedAlignmentsServiceServer
	service *alignments.Service
}

func (h *GRPCHandler) GetAlignment(ctx context.Context, req *pb.GetAlignmentRequest) (*pb.GetAlignmentResponse, error) {
	record, err := h.service.GetAlignment(ctx, req.GetSlug())
	if err != nil {
		return nil, err
	}
	detail := &pb.Alignment{Slug: record.Slug, Name: record.Name, Abbreviation: record.Abbreviation, Description: record.Description}

	return &pb.GetAlignmentResponse{Alignment: detail}, nil
}
