package inbound

import (
	"context"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/monsters/v1"
	"github.com/prodzombie/quintaedizione.api/internal/monsters"
	platformgrpc "github.com/prodzombie/quintaedizione.api/internal/platform/grpc"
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
	armorClass := make([]*pb.ArmorClass, 0, len(record.ArmorClass))
	for _, armor := range record.ArmorClass {
		armorReferences := toReferences(armor.Armor)
		armorClass = append(armorClass, &pb.ArmorClass{
			Type: armor.Type, Value: armor.Value, Armor: armorReferences,
			Condition: toReference(armor.Condition), Spell: toReference(armor.Spell), Description: armor.Description,
		})
	}
	return &pb.GetMonsterResponse{Monster: &pb.Monster{
		Slug: record.Slug, Name: record.Name, Size: record.Size,
		SwimSpeed: record.Speed.Swim, Type: record.Type,
		ChallengeRating: record.ChallengeRating, Xp: record.XP,
		ArmorClass: armorClass, DamageResistances: record.DamageResistances,
		DamageVulnerabilities: record.DamageVulnerabilities, DamageImmunities: record.DamageImmunities,
		ConditionImmunities: toReferences(record.ConditionImmunities),
	}}, nil
}

func toReference(reference *monsters.Reference) *pb.Reference {
	if reference == nil {
		return nil
	}
	return &pb.Reference{Slug: reference.Slug, Name: reference.Name}
}

func toReferences(references []monsters.Reference) []*pb.Reference {
	result := make([]*pb.Reference, 0, len(references))
	for i := range references {
		result = append(result, toReference(&references[i]))
	}
	return result
}
