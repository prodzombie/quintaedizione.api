package inbound

import (
	"context"
	"encoding/json"
	"net/url"
	"strconv"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/spells/v1"
	platformgrpc "github.com/prodzombie/quintaedizione.api/internal/platform/grpc"
	"google.golang.org/protobuf/encoding/protojson"
)

type GRPCHandler struct {
	pb.UnimplementedSpellsServiceServer
	service DetailService
	list    platformgrpc.PageReader
}

func NewGRPCHandler(service DetailService, list platformgrpc.PageReader) *GRPCHandler {
	return &GRPCHandler{service: service, list: list}
}

func (h *GRPCHandler) ListSpells(ctx context.Context, req *pb.ListSpellsRequest) (*pb.ListSpellsResponse, error) {
	var filters url.Values
	if req != nil && req.Level != nil {
		filters = url.Values{"level": {strconv.FormatInt(int64(req.GetLevel()), 10)}}
	}
	items, next, err := h.list(ctx, req.GetPageSize(), req.GetPageToken(), filters)
	if err != nil {
		return nil, platformgrpc.ReadError(err, "spells", "")
	}
	response := &pb.ListSpellsResponse{NextPageToken: next}
	for _, item := range items {
		response.Items = append(response.Items, &pb.SpellSummary{Slug: item.Slug, Name: item.Name})
	}
	return response, nil
}

func (h *GRPCHandler) GetSpell(ctx context.Context, req *pb.GetSpellRequest) (*pb.GetSpellResponse, error) {
	if err := platformgrpc.ValidateSlug(req.GetSlug()); err != nil {
		return nil, err
	}
	record, err := h.service.GetDetail(ctx, req.GetSlug())
	if err != nil {
		return nil, platformgrpc.ReadError(err, "spell", req.GetSlug())
	}
	data, err := json.Marshal(record.Detail())
	if err != nil {
		return nil, platformgrpc.ReadError(err, "spell", req.GetSlug())
	}
	spell := &pb.Spell{}
	if err := protojson.Unmarshal(data, spell); err != nil {
		return nil, platformgrpc.ReadError(err, "spell", req.GetSlug())
	}
	return &pb.GetSpellResponse{Spell: spell}, nil
}
