package inbound

import (
	"context"
	pb "github.com/prodzombie/quintaedizione.api/api/proto/abilities/v1"
	"github.com/prodzombie/quintaedizione.api/internal/abilities"
)

type GRPCHandler struct {
	pb.UnimplementedAbilitiesServiceServer
	service *abilities.Service
}

func (h *GRPCHandler) GetAbilityScore(ctx context.Context, req *pb.GetAbilityScoreRequest) (*pb.GetAbilityScoreResponse, error) {
	record, err := h.service.GetAbilityScore(ctx, req.GetSlug())
	if err != nil {
		return nil, err
	}
	detail := &pb.AbilityScore{Slug: record.Slug, Name: record.Name, FullName: record.FullName}

	return &pb.GetAbilityScoreResponse{AbilityScore: detail}, nil
}
