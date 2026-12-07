package inbound

import (
	"context"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/monsters/v1"
)

type GRPCHandler struct {
	pb.UnimplementedMonstersServiceServer
	service DetailService
}

func (h *GRPCHandler) GetMonster(ctx context.Context, req *pb.GetMonsterRequest) (*pb.GetMonsterResponse, error) {
	record, err := h.service.GetDetail(ctx, req.GetSlug())
	if err != nil {
		return nil, err
	}
	slug, _ := (*record)["slug"].(string)
	name, _ := (*record)["name"].(string)
	size, _ := (*record)["size"].(string)
	return &pb.GetMonsterResponse{Monster: &pb.Monster{Slug: slug, Name: name, Size: size}}, nil
}
