package inbound

import (
	"context"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/spells/v1"
)

type GRPCHandler struct {
	pb.UnimplementedSpellsServiceServer
	service DetailService
}

func (h *GRPCHandler) GetSpell(ctx context.Context, req *pb.GetSpellRequest) (*pb.GetSpellResponse, error) {
	record, err := h.service.GetDetail(ctx, req.GetSlug())
	if err != nil {
		return nil, err
	}
	slug, _ := (*record)["slug"].(string)
	name, _ := (*record)["name"].(string)
	castingRange, _ := (*record)["range"].(string)
	return &pb.GetSpellResponse{Spell: &pb.Spell{Slug: slug, Name: name, Range: castingRange}}, nil
}
