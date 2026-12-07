package inbound

import (
	"context"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/spells/v1"
	platformgrpc "github.com/prodzombie/quintaedizione.api/internal/platform/grpc"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
)

type GRPCHandler struct {
	pb.UnimplementedSpellsServiceServer
	service DetailService
	list    func(context.Context) ([]platformmongo.Summary, error)
}

func NewGRPCHandler(service DetailService, list func(context.Context) ([]platformmongo.Summary, error)) *GRPCHandler {
	return &GRPCHandler{service: service, list: list}
}

func (h *GRPCHandler) ListSpells(ctx context.Context, req *pb.ListSpellsRequest) (*pb.ListSpellsResponse, error) {
	items, err := h.list(ctx)
	if err != nil {
		return nil, platformgrpc.ReadError(err, "spells", "")
	}
	response := &pb.ListSpellsResponse{}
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
	slug, _ := (*record)["slug"].(string)
	name, _ := (*record)["name"].(string)
	castingRange, _ := (*record)["range"].(string)
	return &pb.GetSpellResponse{Spell: &pb.Spell{Slug: slug, Name: name, Range: castingRange, SchoolSlug: platformmongo.StringField((*record)["school"], "slug")}}, nil
}
