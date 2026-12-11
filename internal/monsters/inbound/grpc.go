package inbound

import (
	"context"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/monsters/v1"
	platformgrpc "github.com/prodzombie/quintaedizione.api/internal/platform/grpc"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
)

type GRPCHandler struct {
	pb.UnimplementedMonstersServiceServer
	service DetailService
	list    platformgrpc.PageReader
}

func NewGRPCHandler(service DetailService, list platformgrpc.PageReader) *GRPCHandler {
	return &GRPCHandler{service: service, list: list}
}

func (h *GRPCHandler) ListMonsters(ctx context.Context, req *pb.ListMonstersRequest) (*pb.ListMonstersResponse, error) {
	items, next, err := h.list(ctx, req.GetPageSize(), req.GetPageToken(), nil)
	if err != nil {
		return nil, platformgrpc.ReadError(err, "monsters", "")
	}
	response := &pb.ListMonstersResponse{NextPageToken: next}
	for _, item := range items {
		response.Items = append(response.Items, &pb.MonsterSummary{Slug: item.Slug, Name: item.Name})
	}
	return response, nil
}

func (h *GRPCHandler) GetMonster(ctx context.Context, req *pb.GetMonsterRequest) (*pb.GetMonsterResponse, error) {
	if err := platformgrpc.ValidateSlug(req.GetSlug()); err != nil {
		return nil, err
	}
	record, err := h.service.GetDetail(ctx, req.GetSlug())
	if err != nil {
		return nil, platformgrpc.ReadError(err, "monster", req.GetSlug())
	}
	slug, _ := (*record)["slug"].(string)
	name, _ := (*record)["name"].(string)
	size, _ := (*record)["size"].(string)
	creatureType, _ := (*record)["type"].(string)
	return &pb.GetMonsterResponse{Monster: &pb.Monster{
		Slug: slug, Name: name, Size: size,
		SwimSpeed: platformmongo.StringField((*record)["speed"], "swim"),
		Type:      creatureType, ChallengeRating: numberField((*record)["challenge_rating"]), Xp: integerField((*record)["xp"]),
	}}, nil
}

func numberField(value any) float64 {
	switch number := value.(type) {
	case float64:
		return number
	case float32:
		return float64(number)
	case int:
		return float64(number)
	case int32:
		return float64(number)
	case int64:
		return float64(number)
	case uint32:
		return float64(number)
	case uint64:
		return float64(number)
	default:
		return 0
	}
}

func integerField(value any) int64 {
	return int64(numberField(value))
}
