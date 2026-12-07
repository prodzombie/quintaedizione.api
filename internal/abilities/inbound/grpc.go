package inbound

import (
	"context"

	pb "github.com/prodzombie/quintaedizione.api/api/proto/abilities/v1"
	"github.com/prodzombie/quintaedizione.api/internal/abilities"
	platformgrpc "github.com/prodzombie/quintaedizione.api/internal/platform/grpc"
	platformmongo "github.com/prodzombie/quintaedizione.api/internal/platform/mongo"
)

type GRPCHandler struct {
	listSkills        func(context.Context) ([]platformmongo.Summary, error)
	listAbilityScores platformgrpc.PageReader
	pb.UnimplementedAbilitiesServiceServer
	service *abilities.Service
}

func (h *GRPCHandler) GetAbilityScore(ctx context.Context, req *pb.GetAbilityScoreRequest) (*pb.GetAbilityScoreResponse, error) {
	if err := platformgrpc.ValidateSlug(req.GetSlug()); err != nil {
		return nil, err
	}
	record, err := h.service.GetAbilityScore(ctx, req.GetSlug())
	if err != nil {
		return nil, platformgrpc.ReadError(err, "ability score", req.GetSlug())
	}
	detail := &pb.AbilityScore{Slug: record.Slug, Name: record.Name, FullName: record.FullName}

	return &pb.GetAbilityScoreResponse{AbilityScore: detail}, nil
}

func (h *GRPCHandler) GetSkill(ctx context.Context, req *pb.GetSkillRequest) (*pb.GetSkillResponse, error) {
	if err := platformgrpc.ValidateSlug(req.GetSlug()); err != nil {
		return nil, err
	}
	record, err := h.service.GetSkill(ctx, req.GetSlug())
	if err != nil {
		return nil, platformgrpc.ReadError(err, "skill", req.GetSlug())
	}
	detail := &pb.Skill{Slug: record.Slug, Name: record.Name}
	if ref := record.AbilityScore; ref != nil {
		detail.AbilityScore = &pb.AbilityReference{Slug: ref.Slug, Name: ref.Name}
	}
	return &pb.GetSkillResponse{Skill: detail}, nil
}

func (h *GRPCHandler) ListAbilityScores(ctx context.Context, req *pb.ListAbilityScoresRequest) (*pb.ListAbilityScoresResponse, error) {

	records, next, err := h.listAbilityScores(ctx, req.GetPageSize(), req.GetPageToken(), nil)
	if err != nil {
		return nil, platformgrpc.ReadError(err, "ability scores", "")
	}
	response := &pb.ListAbilityScoresResponse{NextPageToken: next}
	for _, record := range records {
		response.Items = append(response.Items, &pb.Summary{Slug: record.Slug, Name: record.Name})
	}
	return response, nil
}

func NewGRPCHandler(service *abilities.Service, listAbilityScores platformgrpc.PageReader, listSkills func(context.Context) ([]platformmongo.Summary, error)) *GRPCHandler {
	return &GRPCHandler{service: service, listAbilityScores: listAbilityScores, listSkills: listSkills}
}

func (h *GRPCHandler) ListSkills(ctx context.Context, req *pb.ListSkillsRequest) (*pb.ListSkillsResponse, error) {
	records, err := h.listSkills(ctx)
	if err != nil {
		return nil, platformgrpc.ReadError(err, "skills", "")
	}
	response := &pb.ListSkillsResponse{}
	for _, record := range records {
		response.Items = append(response.Items, &pb.Summary{Slug: record.Slug, Name: record.Name})
	}
	return response, nil
}
