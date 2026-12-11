package inbound

import (
	"context"
	"encoding/json"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/monsters/v1"
	platformgrpc "github.com/prodzombie/quintaedizione.api/internal/platform/grpc"
	"google.golang.org/protobuf/encoding/protojson"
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
	data, err := json.Marshal(record)
	if err != nil {
		return nil, platformgrpc.ReadError(err, "monster", req.GetSlug())
	}
	monster := &pb.Monster{}
	if err := (protojson.UnmarshalOptions{}).Unmarshal(data, monster); err != nil {
		return nil, platformgrpc.ReadError(err, "monster", req.GetSlug())
	}
	monster.SwimSpeed = record.Speed.Swim
	return &pb.GetMonsterResponse{Monster: monster}, nil
}
